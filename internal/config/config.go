// Package config reads and writes spotigo's only state file, ~/.spotigo/config.json.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/ClasherGeek77/spotigo/internal/platform"
)

const (
	dirName  = ".spotigo"
	fileName = "config.json"

	// HomeEnv, when set, replaces ~/.spotigo as the folder for the config, profile, log and instance lock. It lets
	// a second, independent spotigo run (tests, demos, a portable install) without touching the normal one.
	HomeEnv = "SPOTIGO_HOME"
)

// Config is the only state spotigo keeps. Bumping SpoofChromeMajor is the whole
// "upgrade" when Spotify starts complaining about the browser version.
type Config struct {
	ChromeBin         string `json:"chrome_bin"`
	ExtensionDir      string `json:"extension_dir"`
	ProfileDir        string `json:"profile_dir"`
	SpoofChromeMajor  int    `json:"spoof_chrome_major"`
	SpoofChromeFull   string `json:"spoof_chrome_full"`
	StartURL          string `json:"start_url"`
	LeanFlags         bool   `json:"lean_flags"`
	DisableGPU        bool   `json:"disable_gpu"`
	JSHeapLimitMB     int    `json:"js_heap_limit_mb"`
	WidevineSourceDir string `json:"widevine_source_dir"`
	DisableAutoUA     bool   `json:"disable_auto_ua"`
	LastUACheck       string `json:"last_ua_check"`
}

// Dir returns the directory that holds the config, the profile, the log and the instance lock: $SPOTIGO_HOME when
// it is set, otherwise ~/.spotigo.
func Dir() (string, error) {
	override := os.Getenv(HomeEnv)
	if override != "" {
		return override, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("finding the home directory: %w", err)
	}
	return filepath.Join(home, dirName), nil
}

// Path returns the full path of the config file.
func Path() (string, error) {
	base, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, fileName), nil
}

// Default returns the config used on a first run.
func Default() (Config, error) {
	base, err := Dir()
	if err != nil {
		return Config{}, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return Config{}, fmt.Errorf("finding the home directory: %w", err)
	}
	config := Config{
		ChromeBin:         platform.DefaultChromeBin(runtime.GOOS),
		ExtensionDir:      filepath.Join(base, "extension"),
		ProfileDir:        filepath.Join(base, "profile"),
		SpoofChromeMajor:  160,
		SpoofChromeFull:   "160.0.0.0",
		StartURL:          "https://open.spotify.com/",
		LeanFlags:         true,
		DisableGPU:        false,
		JSHeapLimitMB:     512,
		WidevineSourceDir: platform.DefaultWidevineDir(runtime.GOOS, home),
	}
	return config, nil
}

// Load reads the config file and writes the defaults first if it does not exist yet.
func Load() (Config, error) {
	path, err := Path()
	if err != nil {
		return Config{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return createDefault()
	}
	if err != nil {
		return Config{}, fmt.Errorf("reading %s: %w", path, err)
	}
	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return Config{}, fmt.Errorf("parsing %s: %w", path, err)
	}
	return config, nil
}

func createDefault() (Config, error) {
	config, err := Default()
	if err != nil {
		return Config{}, err
	}
	err = Save(config)
	if err != nil {
		return Config{}, err
	}
	return config, nil
}

// Save writes the config file with owner-only permissions.
func Save(config Config) error {
	path, err := Path()
	if err != nil {
		return err
	}
	err = os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil {
		return fmt.Errorf("creating %s: %w", filepath.Dir(path), err)
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding the config: %w", err)
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o600)
}
