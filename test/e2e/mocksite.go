//go:build e2e

// Package e2e runs the real ad-blocker extension in a real Chrome against a mock of open.spotify.com, to catch the
// failures unit tests cannot see: hooks installed too late, redirects Chrome refuses, ads that never leave the player.
//
// The mock behaves like the parts of Spotify that matter here: a service worker that controls the page, a dealer
// websocket and a playback-state request opened by the first script of the page, and ad audio on
// adstudio-assets.scdn.co that only plays when the ad blocker replaces it.
package e2e

import (
	"bytes"
	"crypto/sha1" // #nosec G505 -- RFC 6455 defines the websocket accept key with SHA-1
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

//go:embed testdata/index.html testdata/sw.js
var mockFiles embed.FS

const (
	playerHost  = "open.spotify.com"
	adHost      = "adstudio-assets.scdn.co"
	noopHost    = "blockify.b-cdn.net"
	dealerHost  = "gew4-dealer.g2.spotify.com"
	stateURL    = "/track-playback/v1/devices/mock/state"
	noopPath    = "/noop-1s.mp4"
	frameDelay  = 300 * time.Millisecond
	websocketID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

	// stateWithFetchAd is the answer to the playback-state request: an ad track with one file id.
	stateWithFetchAd = `{"state_machine":{"tracks":[{"content_type":"AD",` +
		`"manifest":{"file_ids_mp3":[{"file_id":"adfile-fetch"}]}}]}}`

	// stateWithSocketAd is the dealer message that announces another ad.
	stateWithSocketAd = `{"payloads":[{"type":"replace_state","state_ref":{"state_index":1},` +
		`"state_machine":{"tracks":[{"content_type":"AD","manifest":{"file_ids_mp3":[{"file_id":"adfile-ws"}]}}]}}]}`
)

// mockSite is an HTTPS server that answers for every host the scenario touches. Chrome is pointed at it with a host
// resolver rule, so the page really is served from https://open.spotify.com/.
type mockSite struct {
	server *httptest.Server
	noop   []byte

	mutex     sync.Mutex
	adRequest []string
}

// newMockSite starts the mock. extensionDir supplies the noop video the ad blocker redirects ads to, so the mock
// serves exactly the file the real CDN serves.
func newMockSite(t *testing.T, extensionDir string) *mockSite {
	noop, err := os.ReadFile(filepath.Join(extensionDir, "web_accessible_resources", "noop-1s.mp4"))
	if err != nil {
		t.Fatalf("reading the noop video from the extension: %v", err)
	}
	site := &mockSite{noop: noop}
	site.server = httptest.NewTLSServer(site)
	t.Cleanup(site.server.Close)
	return site
}

// port returns the TCP port the mock listens on.
func (site *mockSite) port() string {
	_, port, err := net.SplitHostPort(site.server.Listener.Addr().String())
	if err != nil {
		return ""
	}
	return port
}

// spkiHash returns the base64 SHA-256 of the mock's public key, the form Chrome's
// --ignore-certificate-errors-spki-list flag takes. Treating the certificate as trusted (not as an error) is what
// lets a service worker register on it.
func (site *mockSite) spkiHash() string {
	certificate := site.server.Certificate()
	sum := sha256.Sum256(certificate.RawSubjectPublicKeyInfo)
	return base64.StdEncoding.EncodeToString(sum[:])
}

// ServeHTTP routes by the Host header, because every host name resolves to this one server.
func (site *mockSite) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	host := hostName(request)
	switch host {
	case noopHost:
		site.serveNoop(writer, request)
	case adHost:
		site.recordAdRequest(request)
		serveUnblockedAd(writer, request)
	case dealerHost:
		serveDealer(writer, request)
	case playerHost:
		servePlayer(writer, request)
	default:
		http.NotFound(writer, request)
	}
}

func (site *mockSite) recordAdRequest(request *http.Request) {
	site.mutex.Lock()
	defer site.mutex.Unlock()
	site.adRequest = append(site.adRequest, request.URL.Path)
}

// adRequests lists the ad files that reached the ad CDN. An ad that the ad blocker redirected away never gets here,
// and neither does one whose redirect Chrome refused, which is how the two failures are told apart from a rule that
// simply did not match.
func (site *mockSite) adRequests() []string {
	site.mutex.Lock()
	defer site.mutex.Unlock()
	return append([]string(nil), site.adRequest...)
}

func hostName(request *http.Request) string {
	host, _, err := net.SplitHostPort(request.Host)
	if err != nil {
		return request.Host
	}
	return host
}

func (site *mockSite) serveNoop(writer http.ResponseWriter, request *http.Request) {
	if request.URL.Path != noopPath {
		http.NotFound(writer, request)
		return
	}
	writer.Header().Set("Content-Type", "video/mp4")
	http.ServeContent(writer, request, "noop-1s.mp4", time.Time{}, bytes.NewReader(site.noop))
}

// serveUnblockedAd is what the ad CDN returns when nothing replaced the request: bytes that are not audio, so the
// media element ends in a format error exactly like an ad the player cannot use.
func serveUnblockedAd(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "audio/mpeg")
	http.ServeContent(writer, request, "ad.mp3", time.Time{}, bytes.NewReader(make([]byte, 4096)))
}

func servePlayer(writer http.ResponseWriter, request *http.Request) {
	switch request.URL.Path {
	case "/", "/index.html":
		serveEmbedded(writer, "testdata/index.html", "text/html; charset=utf-8")
	case "/sw.js":
		serveEmbedded(writer, "testdata/sw.js", "text/javascript")
	case stateURL:
		writer.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(writer, stateWithFetchAd)
	default:
		http.NotFound(writer, request)
	}
}

func serveEmbedded(writer http.ResponseWriter, name string, contentType string) {
	content, err := mockFiles.ReadFile(name)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}
	writer.Header().Set("Content-Type", contentType)
	_, _ = writer.Write(content)
}

// serveDealer accepts the websocket upgrade and, a moment later, sends the state message that announces an ad.
func serveDealer(writer http.ResponseWriter, request *http.Request) {
	hijacker, ok := writer.(http.Hijacker)
	if !ok {
		http.Error(writer, "no hijack support", http.StatusInternalServerError)
		return
	}
	connection, _, err := hijacker.Hijack()
	if err != nil {
		return
	}
	defer connection.Close()
	accept := websocketAccept(request.Header.Get("Sec-WebSocket-Key"))
	handshake := "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + accept + "\r\n\r\n"
	_, err = connection.Write([]byte(handshake))
	if err != nil {
		return
	}
	time.Sleep(frameDelay)
	_, err = connection.Write(textFrame(stateWithSocketAd))
	if err != nil {
		return
	}
	_, _ = io.Copy(io.Discard, connection)
}

func websocketAccept(key string) string {
	sum := sha1.Sum([]byte(strings.TrimSpace(key) + websocketID)) // #nosec G401 -- protocol requirement
	return base64.StdEncoding.EncodeToString(sum[:])
}

// textFrame builds one unmasked server-to-client websocket text frame.
func textFrame(message string) []byte {
	payload := []byte(message)
	var header []byte
	switch {
	case len(payload) < 126:
		header = []byte{0x81, byte(len(payload))}
	default:
		header = []byte{0x81, 126, byte(len(payload) >> 8), byte(len(payload))}
	}
	return append(header, payload...)
}
