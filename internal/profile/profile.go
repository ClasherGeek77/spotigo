// Package profile prepares the dedicated Chrome profile before every start: saved sessions are cleared, the
// single-purpose browser prefs are set and the Widevine CDM is copied in.
package profile

import (
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/ClasherGeek77/spotigo/internal/config"
)

// Prepare makes the profile directory ready for a start.
func Prepare(cfg config.Config) error {
	err := os.MkdirAll(cfg.ProfileDir, 0o700)
	if err != nil {
		return fmt.Errorf("creating the profile directory: %w", err)
	}
	ClearSavedSession(cfg.ProfileDir)
	LockDownBrowserFeatures(cfg.ProfileDir)
	return installWidevine(cfg)
}

// ClearSavedSession removes Chrome's saved window/tab state. Chrome restores it on the next start (always after a
// kill or crash), which brought back an old tabbed window next to the single app window. The login lives in the
// cookie store, not in these files, so nothing the user cares about is lost.
func ClearSavedSession(profileDir string) {
	sessionPaths := []string{
		filepath.Join(profileDir, "Sessions"),
		filepath.Join(profileDir, "Default", "Sessions"),
		filepath.Join(profileDir, "Default", "Current Session"),
		filepath.Join(profileDir, "Default", "Current Tabs"),
		filepath.Join(profileDir, "Default", "Last Session"),
		filepath.Join(profileDir, "Default", "Last Tabs"),
	}
	for _, path := range sessionPaths {
		err := os.RemoveAll(path)
		if err != nil {
			log.Printf("could not clear saved session %s: %v", path, err)
		}
	}
}

// installWidevine gives the profile the Widevine CDM that the normal Chrome profile already downloaded, because
// Spotify cannot play audio without it and the component updater is slow on a fresh profile.
func installWidevine(cfg config.Config) error {
	target := filepath.Join(cfg.ProfileDir, "WidevineCdm")
	if pathExists(target) {
		return nil
	}
	if !pathExists(cfg.WidevineSourceDir) {
		log.Printf("no Widevine source at %s, Chrome will download it on first run", cfg.WidevineSourceDir)
		return nil
	}
	log.Printf("copying Widevine CDM into the spotigo profile")
	return copyTree(cfg.WidevineSourceDir, target)
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// treeCopier copies a directory tree; it is a type so filepath.WalkDir gets a named method, not a closure.
type treeCopier struct {
	source string
	target string
}

func copyTree(source string, target string) error {
	copier := treeCopier{source: source, target: target}
	return filepath.WalkDir(source, copier.visit)
}

func (copier treeCopier) visit(path string, entry fs.DirEntry, walkErr error) error {
	if walkErr != nil {
		return walkErr
	}
	relative, err := filepath.Rel(copier.source, path)
	if err != nil {
		return err
	}
	destination := filepath.Join(copier.target, relative)
	if entry.IsDir() {
		return os.MkdirAll(destination, 0o755)
	}
	info, err := entry.Info()
	if err != nil {
		return err
	}
	return copyFile(path, destination, info.Mode())
}

func copyFile(source string, destination string, mode os.FileMode) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.OpenFile(destination, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer output.Close()
	_, err = io.Copy(output, input)
	return err
}
