// Package logging mirrors the standard logger to ~/.spotigo/spotigo.log, because an app started from Finder or
// Launchpad has no terminal.
package logging

import (
	"io"
	"log"
	"os"
	"path/filepath"
)

const (
	// FileName is the log file inside the spotigo directory.
	FileName = "spotigo.log"
	// MaxBytes is the size at which the log is started over on the next run.
	MaxBytes = 512 * 1024
)

// Setup sends the standard logger to stderr and to the log file in dir. When the file cannot be opened the logger
// keeps writing to stderr only.
func Setup(dir string) {
	err := os.MkdirAll(dir, 0o755)
	if err != nil {
		return
	}
	file, err := os.OpenFile(filepath.Join(dir, FileName), openFlags(dir), 0o600)
	if err != nil {
		return
	}
	log.SetOutput(io.MultiWriter(os.Stderr, file))
}

// openFlags appends to the log, or truncates it once it has grown past MaxBytes.
func openFlags(dir string) int {
	flags := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	info, err := os.Stat(filepath.Join(dir, FileName))
	if err == nil && info.Size() > MaxBytes {
		return os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	}
	return flags
}
