package bundle

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ClasherGeek77/spotigo/internal/config"
)

// appFixture builds a minimal Spotigo.app layout and returns the path of the launcher inside it.
func appFixture(t *testing.T) string {
	t.Helper()
	app := filepath.Join(t.TempDir(), "Spotigo.app", "Contents")
	macos := filepath.Join(app, "MacOS")
	extension := filepath.Join(app, "Resources", "extension")
	for _, folder := range []string{macos, extension} {
		err := os.MkdirAll(folder, 0o755)
		if err != nil {
			t.Fatal(err)
		}
	}
	files := []string{
		filepath.Join(macos, "Spotigo"),
		filepath.Join(macos, "Google Chrome"),
		filepath.Join(extension, "manifest.json"),
	}
	for _, file := range files {
		err := os.WriteFile(file, []byte("x"), 0o755)
		if err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(macos, "Spotigo")
}

func TestChromeNextToFindsTheClone(t *testing.T) {
	launcher := appFixture(t)
	got := ChromeNextTo(launcher)
	want := filepath.Join(filepath.Dir(launcher), "Google Chrome")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestChromeNextToIgnoresPlainBinary(t *testing.T) {
	plain := filepath.Join(t.TempDir(), "spotigo")
	got := ChromeNextTo(plain)
	if got != "" {
		t.Fatalf("got %q, want empty outside a bundle", got)
	}
}

func TestChromeNextToDoesNotReturnItself(t *testing.T) {
	launcher := appFixture(t)
	chrome := filepath.Join(filepath.Dir(launcher), "Google Chrome")
	got := ChromeNextTo(chrome)
	if got != "" {
		t.Fatalf("got %q, a Chrome binary must not treat itself as its clone", got)
	}
}

func TestExtensionForFindsBundledExtension(t *testing.T) {
	launcher := appFixture(t)
	got := ExtensionFor(launcher)
	want := filepath.Join(filepath.Dir(filepath.Dir(launcher)), "Resources", "extension")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExtensionForNeedsManifest(t *testing.T) {
	launcher := appFixture(t)
	manifest := filepath.Join(filepath.Dir(filepath.Dir(launcher)), "Resources", "extension", "manifest.json")
	err := os.Remove(manifest)
	if err != nil {
		t.Fatal(err)
	}
	got := ExtensionFor(launcher)
	if got != "" {
		t.Fatalf("got %q, want empty without a manifest", got)
	}
}

func TestConfiguredPathsAreUsedOutsideABundle(t *testing.T) {
	cfg := config.Config{ChromeBin: "/opt/chrome", ExtensionDir: "/opt/extension"}
	chrome := ChromeBin(cfg)
	if chrome != "/opt/chrome" {
		t.Fatalf("chrome = %q, want the configured path", chrome)
	}
	extension := ExtensionDir(cfg)
	if extension != "/opt/extension" {
		t.Fatalf("extension = %q, want the configured path", extension)
	}
}

func TestReopenGuardForFindsTheLibrary(t *testing.T) {
	launcher := appFixture(t)
	frameworks := filepath.Join(filepath.Dir(filepath.Dir(launcher)), "Frameworks")
	err := os.MkdirAll(frameworks, 0o755)
	if err != nil {
		t.Fatal(err)
	}
	library := filepath.Join(frameworks, "libspotigo_reopenguard.dylib")
	err = os.WriteFile(library, []byte("x"), 0o755)
	if err != nil {
		t.Fatal(err)
	}
	got := ReopenGuardFor(launcher)
	if got != library {
		t.Fatalf("got %q, want %q", got, library)
	}
}

func TestReopenGuardForIsEmptyWithoutTheLibrary(t *testing.T) {
	launcher := appFixture(t)
	got := ReopenGuardFor(launcher)
	if got != "" {
		t.Fatalf("got %q, want empty when the library was not built", got)
	}
}
