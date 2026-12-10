// Package platform holds everything that differs between macOS, Windows and Linux: where Chrome and its Widevine
// CDM live, which operating system the browser identity claims, and which Chrome release channel to follow.
//
// Every function takes the OS as a parameter so each platform can be tested on any machine; the *Current helpers
// pass runtime.GOOS.
package platform

import (
	"os"
	"path/filepath"
	"runtime"
)

// Supported operating systems, named as runtime.GOOS spells them.
const (
	Darwin  = "darwin"
	Windows = "windows"
	Linux   = "linux"
)

// Identity is the browser identity spotigo presents for one operating system. It matches Chrome's reduced
// user agent format, so the user agent string, the Sec-CH-UA client hints and navigator.platform all agree.
type Identity struct {
	// UserAgentToken is the parenthesised platform part of the user agent string.
	UserAgentToken string
	// HintsPlatform is the Sec-CH-UA-Platform value.
	HintsPlatform string
	// HintsPlatformVersion is the Sec-CH-UA-Platform-Version value.
	HintsPlatformVersion string
	// NavigatorPlatform is navigator.platform.
	NavigatorPlatform string
	// Architecture is the Sec-CH-UA-Arch value.
	Architecture string
}

// IdentityFor returns the identity for an operating system. Unknown systems get the Linux identity.
func IdentityFor(goos string) Identity {
	switch goos {
	case Darwin:
		return Identity{
			UserAgentToken:       "Macintosh; Intel Mac OS X 10_15_7",
			HintsPlatform:        "macOS",
			HintsPlatformVersion: "10.15.7",
			NavigatorPlatform:    "MacIntel",
			Architecture:         "x86",
		}
	case Windows:
		return Identity{
			UserAgentToken:       "Windows NT 10.0; Win64; x64",
			HintsPlatform:        "Windows",
			HintsPlatformVersion: "10.0.0",
			NavigatorPlatform:    "Win32",
			Architecture:         "x86",
		}
	default:
		return Identity{
			UserAgentToken:       "X11; Linux x86_64",
			HintsPlatform:        "Linux",
			HintsPlatformVersion: "6.5.0",
			NavigatorPlatform:    "Linux x86_64",
			Architecture:         "x86",
		}
	}
}

// CurrentIdentity returns the identity for the operating system spotigo runs on.
func CurrentIdentity() Identity {
	return IdentityFor(runtime.GOOS)
}

// VersionsPlatform is the platform id in Google's version-history API whose newest stable Chrome spotigo follows.
func VersionsPlatform(goos string) string {
	switch goos {
	case Darwin:
		return "mac"
	case Windows:
		return "win64"
	default:
		return "linux"
	}
}

// CurrentVersionsPlatform returns VersionsPlatform for the running system.
func CurrentVersionsPlatform() string {
	return VersionsPlatform(runtime.GOOS)
}

// DefaultChromeBin is where Chrome is normally installed. At run time spotigo also searches the PATH and the usual
// Chromium locations when this file does not exist.
func DefaultChromeBin(goos string) string {
	switch goos {
	case Darwin:
		return "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
	case Windows:
		programFiles := os.Getenv("ProgramFiles")
		if programFiles == "" {
			programFiles = `C:\Program Files`
		}
		return filepath.Join(programFiles, "Google", "Chrome", "Application", "chrome.exe")
	default:
		return "/usr/bin/google-chrome"
	}
}

// DefaultWidevineDir is where the normal Chrome profile keeps the Widevine CDM it downloaded. spotigo copies it
// into its own profile because Spotify cannot play audio without it.
func DefaultWidevineDir(goos string, home string) string {
	switch goos {
	case Darwin:
		return filepath.Join(home, "Library", "Application Support", "Google", "Chrome", "WidevineCdm")
	case Windows:
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData == "" {
			localAppData = filepath.Join(home, "AppData", "Local")
		}
		return filepath.Join(localAppData, "Google", "Chrome", "User Data", "WidevineCdm")
	default:
		return filepath.Join(home, ".config", "google-chrome", "WidevineCdm")
	}
}
