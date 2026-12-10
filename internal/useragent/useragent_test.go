package useragent

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ClasherGeek77/spotigo/internal/config"
	"github.com/ClasherGeek77/spotigo/internal/platform"
)

var fixtureNow = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

// stubFetcher is a Fetcher fixture that records how often it was asked.
type stubFetcher struct {
	version string
	err     error
	calls   int
}

func (stub *stubFetcher) Fetch() (string, error) {
	stub.calls++
	return stub.version, stub.err
}

func TestBuildForEachSystem(t *testing.T) {
	cases := []struct {
		goos string
		want string
	}{
		{goos: platform.Darwin, want: "(Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36"},
		{goos: platform.Windows, want: "(Windows NT 10.0; Win64; x64) AppleWebKit/537.36"},
		{goos: platform.Linux, want: "(X11; Linux x86_64) AppleWebKit/537.36"},
	}
	for _, testCase := range cases {
		agent := BuildFor(platform.IdentityFor(testCase.goos), 160)
		if !strings.Contains(agent, testCase.want) {
			t.Errorf("%s: %q does not contain %q", testCase.goos, agent, testCase.want)
		}
		if !strings.Contains(agent, "Chrome/160.0.0.0") {
			t.Errorf("%s: expected Chrome/160.0.0.0 in %q", testCase.goos, agent)
		}
	}
}

func TestVersionsURLUsesPlatformID(t *testing.T) {
	got := VersionsURL("win64")
	if !strings.Contains(got, "/platforms/win64/channels/stable/") {
		t.Fatalf("unexpected URL %q", got)
	}
	if !strings.Contains(got, "orderBy=version%20desc") {
		t.Fatalf("the percent escape must survive formatting: %q", got)
	}
}

func TestMajorOf(t *testing.T) {
	cases := []struct {
		version string
		want    int
		wantErr bool
	}{
		{version: "160.0.8195.19", want: 160},
		{version: "128", want: 128},
		{version: "not-a-version", wantErr: true},
		{version: "", wantErr: true},
	}
	for _, testCase := range cases {
		got, err := MajorOf(testCase.version)
		if testCase.wantErr && err == nil {
			t.Errorf("MajorOf(%q): expected an error", testCase.version)
		}
		if !testCase.wantErr && got != testCase.want {
			t.Errorf("MajorOf(%q) = %d, want %d", testCase.version, got, testCase.want)
		}
	}
}

func TestFullVersionFor(t *testing.T) {
	cases := []struct {
		chosen string
		major  int
		want   string
	}{
		{chosen: "160.0.8195.19", major: 160, want: "160.0.8195.19"},
		{chosen: "161", major: 161, want: "161.0.0.0"},
		{chosen: "161.2", major: 161, want: "161.0.0.0"},
	}
	for _, testCase := range cases {
		got := FullVersionFor(testCase.chosen, testCase.major)
		if got != testCase.want {
			t.Errorf("FullVersionFor(%q) = %q, want %q", testCase.chosen, got, testCase.want)
		}
	}
}

func TestOverrideBrandsMatchUserAgentOnEverySystem(t *testing.T) {
	cfg := config.Config{SpoofChromeMajor: 161, SpoofChromeFull: "161.0.0.0"}
	for _, goos := range []string{platform.Darwin, platform.Windows, platform.Linux} {
		identity := platform.IdentityFor(goos)
		override := OverrideFor(identity, cfg)
		if !strings.Contains(override.UserAgent, "Chrome/161.0.0.0") {
			t.Fatalf("%s: user agent not using 161: %q", goos, override.UserAgent)
		}
		if override.Platform != identity.NavigatorPlatform {
			t.Errorf("%s: navigator.platform = %q", goos, override.Platform)
		}
		if override.UserAgentMetadata.Platform != identity.HintsPlatform {
			t.Errorf("%s: client hints platform = %q", goos, override.UserAgentMetadata.Platform)
		}
		found := false
		for _, brand := range override.UserAgentMetadata.Brands {
			if brand.Brand == "Google Chrome" && brand.Version == "161" {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: Google Chrome 161 brand missing from client hints", goos)
		}
	}
}

func TestApplySetsVersionAndCheckTime(t *testing.T) {
	cfg := config.Config{SpoofChromeMajor: 160}
	err := Apply(&cfg, "162.0.1.2", fixtureNow)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SpoofChromeMajor != 162 || cfg.SpoofChromeFull != "162.0.1.2" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if cfg.LastUACheck != fixtureNow.Format(time.RFC3339) {
		t.Fatalf("check time not stamped: %q", cfg.LastUACheck)
	}
}

func TestApplyRejectsGarbageAndKeepsConfig(t *testing.T) {
	cfg := config.Config{SpoofChromeMajor: 160}
	err := Apply(&cfg, "garbage", fixtureNow)
	if err == nil {
		t.Fatal("expected an error")
	}
	if cfg.SpoofChromeMajor != 160 {
		t.Fatalf("config changed on error: %+v", cfg)
	}
}

func TestRefreshSkipsWhenCheckedRecently(t *testing.T) {
	stub := &stubFetcher{version: "999.0.0.0"}
	cfg := config.Config{SpoofChromeMajor: 160, LastUACheck: fixtureNow.Add(-time.Hour).Format(time.RFC3339)}
	changed, err := Refresh(&cfg, fixtureNow, stub.Fetch)
	if err != nil || changed {
		t.Fatalf("expected no change and no error, got changed=%v err=%v", changed, err)
	}
	if stub.calls != 0 {
		t.Fatalf("version lookup ran %d times, want 0", stub.calls)
	}
}

func TestRefreshSkipsWhenDisabled(t *testing.T) {
	stub := &stubFetcher{version: "999.0.0.0"}
	cfg := config.Config{SpoofChromeMajor: 160, DisableAutoUA: true}
	changed, err := Refresh(&cfg, fixtureNow, stub.Fetch)
	if err != nil || changed {
		t.Fatalf("expected no change and no error, got changed=%v err=%v", changed, err)
	}
	if stub.calls != 0 {
		t.Fatalf("version lookup ran %d times, want 0", stub.calls)
	}
}

func TestRefreshUpdatesWhenDue(t *testing.T) {
	stub := &stubFetcher{version: "161.0.8200.5"}
	cfg := config.Config{SpoofChromeMajor: 160, LastUACheck: fixtureNow.Add(-13 * time.Hour).Format(time.RFC3339)}
	changed, err := Refresh(&cfg, fixtureNow, stub.Fetch)
	if err != nil || !changed {
		t.Fatalf("expected a change, got changed=%v err=%v", changed, err)
	}
	if cfg.SpoofChromeMajor != 161 || cfg.SpoofChromeFull != "161.0.8200.5" {
		t.Fatalf("unexpected config after refresh: %+v", cfg)
	}
}

func TestRefreshKeepsOldVersionOnNetworkError(t *testing.T) {
	stub := &stubFetcher{err: errors.New("offline")}
	cfg := config.Config{SpoofChromeMajor: 160, SpoofChromeFull: "160.0.0.0"}
	changed, err := Refresh(&cfg, fixtureNow, stub.Fetch)
	if err == nil || changed {
		t.Fatalf("expected an error and no change, got changed=%v err=%v", changed, err)
	}
	if cfg.SpoofChromeMajor != 160 {
		t.Fatalf("version must stay 160, got %d", cfg.SpoofChromeMajor)
	}
}

// fixedResponse is an http.Handler fixture that always answers with the same status and body.
type fixedResponse struct {
	status int
	body   string
}

func (response fixedResponse) ServeHTTP(writer http.ResponseWriter, _ *http.Request) {
	writer.WriteHeader(response.status)
	_, _ = writer.Write([]byte(response.body))
}

// versionServer serves a fixed body for the version-history endpoint.
func versionServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(fixedResponse{status: status, body: body})
	t.Cleanup(server.Close)
	return server
}

func TestFetchLatestReadsFirstVersion(t *testing.T) {
	server := versionServer(t, http.StatusOK, `{"versions":[{"version":"160.0.8195.19"},{"version":"159.0.1.1"}]}`)
	got, err := FetchLatest(server.URL, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if got != "160.0.8195.19" {
		t.Fatalf("got %q", got)
	}
}

func TestFetchLatestFailureCases(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{name: "http error", status: http.StatusInternalServerError, body: "boom"},
		{name: "not json", status: http.StatusOK, body: "<html>"},
		{name: "no versions", status: http.StatusOK, body: `{"versions":[]}`},
	}
	for _, testCase := range cases {
		server := versionServer(t, testCase.status, testCase.body)
		_, err := FetchLatest(server.URL, time.Second)
		if err == nil {
			t.Errorf("%s: expected an error", testCase.name)
		}
	}
}
