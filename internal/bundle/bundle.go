// Package bundle finds the files that ship inside Spotigo.app when spotigo runs from the macOS app bundle, and
// falls back to the configured paths when it runs as a plain binary.
//
// Inside the bundle the launcher sits at Contents/MacOS/Spotigo next to the cloned "Google Chrome" executable,
// and the extension lives at Contents/Resources/extension.
package bundle

import (
	"os"
	"path/filepath"

	"github.com/ClasherGeek77/spotigo/internal/config"
)

// ChromeBin returns the Chrome to launch: the clone inside the app bundle if there is one, otherwise the
// configured Chrome. Running Chrome from inside the bundle is what makes macOS show the Spotigo name and icon in
// the Dock instead of Chrome's.
func ChromeBin(cfg config.Config) string {
	bundled := BundledChrome()
	if bundled != "" {
		return bundled
	}
	return cfg.ChromeBin
}

// ExtensionDir returns the extension to load: the copy inside the app bundle if there is one, so the app works
// without the git checkout, otherwise the configured folder.
func ExtensionDir(cfg config.Config) string {
	bundled := BundledExtension()
	if bundled != "" {
		return bundled
	}
	return cfg.ExtensionDir
}

// BundledChrome returns the Chrome executable next to this launcher, or "" when spotigo is not in a bundle.
func BundledChrome() string {
	executable := resolvedExecutable()
	if executable == "" {
		return ""
	}
	return ChromeNextTo(executable)
}

// BundledExtension returns the extension inside the bundle, or "" when spotigo is not in a bundle.
func BundledExtension() string {
	executable := resolvedExecutable()
	if executable == "" {
		return ""
	}
	return ExtensionFor(executable)
}

// ChromeNextTo returns the "Google Chrome" executable that sits in the same folder as the given launcher binary,
// or "" when there is none or the launcher is that executable itself.
func ChromeNextTo(executable string) string {
	candidate := filepath.Join(filepath.Dir(executable), "Google Chrome")
	if candidate == executable {
		return ""
	}
	_, err := os.Stat(candidate)
	if err != nil {
		return ""
	}
	return candidate
}

// ExtensionFor returns Contents/Resources/extension relative to a launcher in Contents/MacOS, or "" when that
// folder has no manifest.
func ExtensionFor(executable string) string {
	candidate := filepath.Join(filepath.Dir(executable), "..", "Resources", "extension")
	_, err := os.Stat(filepath.Join(candidate, "manifest.json"))
	if err != nil {
		return ""
	}
	return filepath.Clean(candidate)
}

// reopenGuardName is the library that stops Chrome opening a New Tab window when the Dock icon of the running app
// is clicked (see macos/reopenguard).
const reopenGuardName = "libspotigo_reopenguard.dylib"

// ReopenGuard returns the Dock-click fix library inside the app bundle, or "" when there is none.
func ReopenGuard() string {
	executable := resolvedExecutable()
	if executable == "" {
		return ""
	}
	return ReopenGuardFor(executable)
}

// ReopenGuardFor returns Contents/Frameworks/libspotigo_reopenguard.dylib relative to a launcher in Contents/MacOS,
// or "" when the file does not exist.
func ReopenGuardFor(executable string) string {
	candidate := filepath.Join(filepath.Dir(executable), "..", "Frameworks", reopenGuardName)
	_, err := os.Stat(candidate)
	if err != nil {
		return ""
	}
	return filepath.Clean(candidate)
}

func resolvedExecutable() string {
	executable, err := os.Executable()
	if err != nil {
		return ""
	}
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return ""
	}
	return resolved
}
