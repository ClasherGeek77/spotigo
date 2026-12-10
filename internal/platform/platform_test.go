package platform

import (
	"strings"
	"testing"
)

func TestIdentityForEachSystem(t *testing.T) {
	cases := []struct {
		goos         string
		wantToken    string
		wantHints    string
		wantNavigate string
	}{
		{goos: Darwin, wantToken: "Macintosh; Intel Mac OS X 10_15_7", wantHints: "macOS", wantNavigate: "MacIntel"},
		{goos: Windows, wantToken: "Windows NT 10.0; Win64; x64", wantHints: "Windows", wantNavigate: "Win32"},
		{goos: Linux, wantToken: "X11; Linux x86_64", wantHints: "Linux", wantNavigate: "Linux x86_64"},
		{goos: "freebsd", wantToken: "X11; Linux x86_64", wantHints: "Linux", wantNavigate: "Linux x86_64"},
	}
	for _, testCase := range cases {
		identity := IdentityFor(testCase.goos)
		if identity.UserAgentToken != testCase.wantToken {
			t.Errorf("%s: token = %q, want %q", testCase.goos, identity.UserAgentToken, testCase.wantToken)
		}
		if identity.HintsPlatform != testCase.wantHints {
			t.Errorf("%s: hints platform = %q, want %q", testCase.goos, identity.HintsPlatform, testCase.wantHints)
		}
		if identity.NavigatorPlatform != testCase.wantNavigate {
			t.Errorf("%s: navigator.platform = %q", testCase.goos, identity.NavigatorPlatform)
		}
	}
}

func TestVersionsPlatform(t *testing.T) {
	cases := map[string]string{Darwin: "mac", Windows: "win64", Linux: "linux", "plan9": "linux"}
	for goos, want := range cases {
		got := VersionsPlatform(goos)
		if got != want {
			t.Errorf("VersionsPlatform(%q) = %q, want %q", goos, got, want)
		}
	}
}

func TestDefaultChromeBin(t *testing.T) {
	t.Setenv("ProgramFiles", `C:\Programs`)
	cases := []struct {
		goos     string
		contains string
	}{
		{goos: Darwin, contains: "Google Chrome.app"},
		{goos: Windows, contains: "chrome.exe"},
		{goos: Linux, contains: "google-chrome"},
	}
	for _, testCase := range cases {
		got := DefaultChromeBin(testCase.goos)
		if !strings.Contains(got, testCase.contains) {
			t.Errorf("DefaultChromeBin(%q) = %q, want it to contain %q", testCase.goos, got, testCase.contains)
		}
	}
}

func TestDefaultWidevineDirIsInsideTheUsersFolders(t *testing.T) {
	t.Setenv("LOCALAPPDATA", "")
	cases := []struct {
		goos     string
		contains string
	}{
		{goos: Darwin, contains: "Application Support"},
		{goos: Windows, contains: "User Data"},
		{goos: Linux, contains: ".config"},
	}
	for _, testCase := range cases {
		got := DefaultWidevineDir(testCase.goos, "/home/user")
		if !strings.Contains(got, testCase.contains) || !strings.HasSuffix(got, "WidevineCdm") {
			t.Errorf("DefaultWidevineDir(%q) = %q", testCase.goos, got)
		}
	}
}
