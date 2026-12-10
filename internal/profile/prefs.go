package profile

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// SetJSONPref sets section.key in a Chrome JSON preference file (creating the file when it does not exist) and
// keeps every other value. Chrome rewrites these files on exit, so callers run it before each start.
func SetJSONPref(path string, section string, key string, value interface{}) error {
	state := map[string]interface{}{}
	data, err := os.ReadFile(path)
	if err == nil {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.UseNumber()
		err = decoder.Decode(&state)
		if err != nil {
			return fmt.Errorf("%s is not valid JSON: %w", path, err)
		}
	}
	sectionMap, isMap := state[section].(map[string]interface{})
	if !isMap {
		sectionMap = map[string]interface{}{}
	}
	sectionMap[key] = value
	state[section] = sectionMap
	updated, err := json.Marshal(state)
	if err != nil {
		return err
	}
	err = os.MkdirAll(filepath.Dir(path), 0o700)
	if err != nil {
		return err
	}
	return os.WriteFile(path, updated, 0o600)
}

// LockDownBrowserFeatures sets the prefs that make the player a single-purpose app: no "you'll need macOS 11"
// banner (same pref as the SuppressUnsupportedOSWarning policy) and no incognito windows (IncognitoModeAvailability
// 1, which also greys out "New Incognito Window" in the menu bar and the Dock menu).
func LockDownBrowserFeatures(profileDir string) {
	err := SetJSONPref(filepath.Join(profileDir, "Local State"), "browser", "suppress_unsupported_os_warning", true)
	if err != nil {
		log.Printf("could not hide the OS warning: %v", err)
	}
	err = SetJSONPref(filepath.Join(profileDir, "Default", "Preferences"), "incognito", "mode_availability", 1)
	if err != nil {
		log.Printf("could not disable incognito: %v", err)
	}
}
