// Package useragent builds the Chrome identity spotigo presents to Spotify and keeps its version current.
//
// Spotify judges the browser by its user agent and client hints, so the version spotigo claims is bumped while
// the real engine stays what is installed.
package useragent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-rod/rod/lib/proto"

	"github.com/ClasherGeek77/spotigo/internal/config"
	"github.com/ClasherGeek77/spotigo/internal/platform"
)

const (
	versionsURLFormat = "https://versionhistory.googleapis.com/v1/chrome/platforms/%s/channels/stable/versions" +
		"?pageSize=1&orderBy=version%%20desc"

	fetchTimeout    = 6 * time.Second
	refreshInterval = 12 * time.Hour
)

// VersionsURL returns Google's version-history API for stable Chrome on a platform id ("mac", "win64", "linux").
func VersionsURL(platformID string) string {
	return fmt.Sprintf(versionsURLFormat, platformID)
}

// Fetcher returns the newest stable Chrome version, such as "160.0.8195.19".
type Fetcher func() (string, error)

// Build returns the reduced (frozen-format) Chrome user agent string for the operating system spotigo runs on.
func Build(major int) string {
	return BuildFor(platform.CurrentIdentity(), major)
}

// BuildFor returns the reduced Chrome user agent string for a given identity.
func BuildFor(identity platform.Identity, major int) string {
	return fmt.Sprintf(
		"Mozilla/5.0 (%s) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/%d.0.0.0 Safari/537.36",
		identity.UserAgentToken,
		major,
	)
}

// Override makes navigator.userAgent, the Sec-CH-UA headers and navigator.userAgentData agree on the same
// spoofed version.
func Override(cfg config.Config) *proto.NetworkSetUserAgentOverride {
	return OverrideFor(platform.CurrentIdentity(), cfg)
}

// OverrideFor is Override for a given identity.
func OverrideFor(identity platform.Identity, cfg config.Config) *proto.NetworkSetUserAgentOverride {
	major := strconv.Itoa(cfg.SpoofChromeMajor)
	full := cfg.SpoofChromeFull
	brands := []*proto.EmulationUserAgentBrandVersion{
		{Brand: "Not;A=Brand", Version: "99"},
		{Brand: "Chromium", Version: major},
		{Brand: "Google Chrome", Version: major},
	}
	fullBrands := []*proto.EmulationUserAgentBrandVersion{
		{Brand: "Not;A=Brand", Version: "99.0.0.0"},
		{Brand: "Chromium", Version: full},
		{Brand: "Google Chrome", Version: full},
	}
	metadata := &proto.EmulationUserAgentMetadata{
		Brands:          brands,
		FullVersionList: fullBrands,
		Platform:        identity.HintsPlatform,
		PlatformVersion: identity.HintsPlatformVersion,
		Architecture:    identity.Architecture,
		Model:           "",
		Mobile:          false,
		Bitness:         "64",
	}
	override := &proto.NetworkSetUserAgentOverride{
		UserAgent:         BuildFor(identity, cfg.SpoofChromeMajor),
		AcceptLanguage:    "en-US,en",
		Platform:          identity.NavigatorPlatform,
		UserAgentMetadata: metadata,
	}
	return override
}

type versionHistory struct {
	Versions []struct {
		Version string `json:"version"`
	} `json:"versions"`
}

// LatestStable asks Google for the newest stable Chrome for this operating system, e.g. "160.0.8195.19".
func LatestStable() (string, error) {
	return FetchLatest(VersionsURL(platform.CurrentVersionsPlatform()), fetchTimeout)
}

// FetchLatest reads the newest version from a version-history endpoint. It is split from LatestStable so tests
// can point it at a local server.
func FetchLatest(url string, timeout time.Duration) (string, error) {
	client := &http.Client{Timeout: timeout}
	response, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("asking for the Chrome version: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("version history returned HTTP %d", response.StatusCode)
	}
	var history versionHistory
	err = json.NewDecoder(response.Body).Decode(&history)
	if err != nil {
		return "", fmt.Errorf("reading the version history: %w", err)
	}
	if len(history.Versions) == 0 {
		return "", fmt.Errorf("version history returned no versions")
	}
	return history.Versions[0].Version, nil
}

// MajorOf turns "160.0.8195.19" into 160.
func MajorOf(version string) (int, error) {
	first := strings.SplitN(version, ".", 2)[0]
	return strconv.Atoi(first)
}

// FullVersionFor keeps a four-part version as given and pads a bare major like "161".
func FullVersionFor(chosen string, major int) string {
	if strings.Count(chosen, ".") == 3 {
		return chosen
	}
	return fmt.Sprintf("%d.0.0.0", major)
}

// Apply sets the spoofed version in the config from a version string and stamps the check time.
func Apply(cfg *config.Config, chosen string, now time.Time) error {
	major, err := MajorOf(chosen)
	if err != nil {
		return fmt.Errorf("bad version %q: %w", chosen, err)
	}
	cfg.SpoofChromeMajor = major
	cfg.SpoofChromeFull = FullVersionFor(chosen, major)
	cfg.LastUACheck = now.Format(time.RFC3339)
	return nil
}

// Refresh keeps the spoofed version equal to Google's newest stable Chrome. It asks at most once per 12 hours,
// and keeps the old version if Google cannot be reached. It returns true when the config changed and needs saving.
func Refresh(cfg *config.Config, now time.Time, fetch Fetcher) (bool, error) {
	if cfg.DisableAutoUA {
		return false, nil
	}
	last, parseErr := time.Parse(time.RFC3339, cfg.LastUACheck)
	if parseErr == nil && now.Sub(last) < refreshInterval {
		return false, nil
	}
	version, err := fetch()
	if err != nil {
		return false, err
	}
	major, err := MajorOf(version)
	if err != nil {
		return false, err
	}
	cfg.LastUACheck = now.Format(time.RFC3339)
	cfg.SpoofChromeMajor = major
	cfg.SpoofChromeFull = version
	return true, nil
}
