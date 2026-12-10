package profile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ClasherGeek77/spotigo/internal/config"
)

// writeFixture creates a file (and its folders) under a temporary profile.
func writeFixture(t *testing.T, path string, content string) {
	t.Helper()
	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(path, []byte(content), 0o644)
	if err != nil {
		t.Fatal(err)
	}
}

func readJSON(t *testing.T, path string) map[string]interface{} {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]interface{}
	err = json.Unmarshal(data, &parsed)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestSetJSONPrefCreatesMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Default", "Preferences")
	err := SetJSONPref(path, "incognito", "mode_availability", 1)
	if err != nil {
		t.Fatal(err)
	}
	section := readJSON(t, path)["incognito"].(map[string]interface{})
	if section["mode_availability"] != float64(1) {
		t.Fatalf("pref not written: %v", section)
	}
}

func TestSetJSONPrefKeepsOtherValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Local State")
	writeFixture(t, path, `{"browser":{"other":"kept"},"untouched":{"a":1}}`)
	err := SetJSONPref(path, "browser", "suppress_unsupported_os_warning", true)
	if err != nil {
		t.Fatal(err)
	}
	parsed := readJSON(t, path)
	browser := parsed["browser"].(map[string]interface{})
	if browser["other"] != "kept" || browser["suppress_unsupported_os_warning"] != true {
		t.Fatalf("browser section wrong: %v", browser)
	}
	if parsed["untouched"] == nil {
		t.Fatal("an unrelated section was lost")
	}
}

func TestSetJSONPrefRefusesBrokenJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Local State")
	writeFixture(t, path, "{broken")
	err := SetJSONPref(path, "browser", "key", true)
	if err == nil {
		t.Fatal("expected an error")
	}
	data, _ := os.ReadFile(path)
	if string(data) != "{broken" {
		t.Fatalf("a broken file must be left alone, got %q", data)
	}
}

func TestLockDownBrowserFeaturesWritesBothPrefs(t *testing.T) {
	profileDir := t.TempDir()
	LockDownBrowserFeatures(profileDir)
	localState := readJSON(t, filepath.Join(profileDir, "Local State"))
	if localState["browser"].(map[string]interface{})["suppress_unsupported_os_warning"] != true {
		t.Fatal("OS warning pref missing")
	}
	preferences := readJSON(t, filepath.Join(profileDir, "Default", "Preferences"))
	if preferences["incognito"].(map[string]interface{})["mode_availability"] != float64(1) {
		t.Fatal("incognito pref missing")
	}
}

func TestClearSavedSessionRemovesSessionStateOnly(t *testing.T) {
	profileDir := t.TempDir()
	removed := []string{
		filepath.Join(profileDir, "Default", "Current Session"),
		filepath.Join(profileDir, "Default", "Last Tabs"),
		filepath.Join(profileDir, "Sessions", "Session_1"),
	}
	kept := filepath.Join(profileDir, "Default", "Cookies")
	for _, path := range removed {
		writeFixture(t, path, "session")
	}
	writeFixture(t, kept, "login")
	ClearSavedSession(profileDir)
	for _, path := range removed {
		if exists(path) {
			t.Errorf("%s should have been removed", path)
		}
	}
	if !exists(kept) {
		t.Fatal("cookies (the login) must survive")
	}
}

func TestPrepareCopiesWidevineOnce(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "WidevineSource")
	writeFixture(t, filepath.Join(source, "1.0", "manifest.json"), "cdm")
	cfg := config.Config{ProfileDir: filepath.Join(root, "profile"), WidevineSourceDir: source}
	err := Prepare(cfg)
	if err != nil {
		t.Fatal(err)
	}
	copied := filepath.Join(cfg.ProfileDir, "WidevineCdm", "1.0", "manifest.json")
	if !exists(copied) {
		t.Fatal("Widevine was not copied into the profile")
	}
	writeFixture(t, copied, "changed by Chrome")
	err = Prepare(cfg)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(copied)
	if string(data) != "changed by Chrome" {
		t.Fatal("an existing Widevine copy must not be overwritten")
	}
}

func TestPrepareWithoutWidevineSourceStillSucceeds(t *testing.T) {
	root := t.TempDir()
	cfg := config.Config{
		ProfileDir:        filepath.Join(root, "profile"),
		WidevineSourceDir: filepath.Join(root, "missing"),
	}
	err := Prepare(cfg)
	if err != nil {
		t.Fatal(err)
	}
}
