package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// homeFixture points the home directory at a temporary folder so the tests never touch the real ~/.spotigo.
func homeFixture(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	return home
}

func TestDefaultUsesDedicatedProfileInsideHome(t *testing.T) {
	home := homeFixture(t)
	config, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	wantProfile := filepath.Join(home, ".spotigo", "profile")
	if config.ProfileDir != wantProfile {
		t.Fatalf("profile dir = %q, want %q", config.ProfileDir, wantProfile)
	}
	if config.StartURL != "https://open.spotify.com/" {
		t.Fatalf("start url = %q", config.StartURL)
	}
	if !config.LeanFlags {
		t.Fatal("lean flags must be on by default")
	}
}

func TestLoadCreatesDefaultFileOnFirstRun(t *testing.T) {
	homeFixture(t)
	config, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	_, statErr := os.Stat(path)
	if statErr != nil {
		t.Fatalf("config file was not written: %v", statErr)
	}
	if config.SpoofChromeMajor == 0 {
		t.Fatal("default config has no spoofed Chrome version")
	}
}

func TestSaveThenLoadRoundTrips(t *testing.T) {
	homeFixture(t)
	want, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	want.SpoofChromeMajor = 171
	want.DisableAutoUA = true
	err = Save(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("round trip changed the config:\n got  %+v\n want %+v", got, want)
	}
}

func TestSaveWritesOwnerOnlyFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no Unix permission bits")
	}
	homeFixture(t)
	err := Save(Config{SpoofChromeMajor: 160})
	if err != nil {
		t.Fatal(err)
	}
	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("config permissions = %v, want 0600", info.Mode().Perm())
	}
}

func TestLoadRejectsBrokenJSON(t *testing.T) {
	homeFixture(t)
	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	err = os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(path, []byte("{not json"), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Load()
	if err == nil {
		t.Fatal("expected an error for a broken config file")
	}
}

func TestDirHonoursSpotigoHome(t *testing.T) {
	homeFixture(t)
	elsewhere := t.TempDir()
	t.Setenv(HomeEnv, elsewhere)
	got, err := Dir()
	if err != nil {
		t.Fatal(err)
	}
	if got != elsewhere {
		t.Fatalf("Dir() = %q, want %q", got, elsewhere)
	}
	cfg, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ProfileDir != filepath.Join(elsewhere, "profile") {
		t.Fatalf("profile dir = %q, want it inside SPOTIGO_HOME", cfg.ProfileDir)
	}
	if cfg.ExtensionDir != filepath.Join(elsewhere, "extension") {
		t.Fatalf("extension dir = %q, want it inside SPOTIGO_HOME", cfg.ExtensionDir)
	}
}
