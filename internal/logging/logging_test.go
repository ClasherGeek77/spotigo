package logging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenFlagsAppendsToSmallLog(t *testing.T) {
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, FileName), []byte("small"), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	flags := openFlags(dir)
	if flags&os.O_APPEND == 0 || flags&os.O_TRUNC != 0 {
		t.Fatalf("a small log must be appended to, flags=%b", flags)
	}
}

func TestOpenFlagsStartsOverWhenLogIsTooBig(t *testing.T) {
	dir := t.TempDir()
	big := strings.Repeat("x", MaxBytes+1)
	err := os.WriteFile(filepath.Join(dir, FileName), []byte(big), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	flags := openFlags(dir)
	if flags&os.O_TRUNC == 0 {
		t.Fatalf("a log past the limit must be truncated, flags=%b", flags)
	}
}

func TestOpenFlagsWithoutLogFileAppends(t *testing.T) {
	flags := openFlags(t.TempDir())
	if flags&os.O_APPEND == 0 {
		t.Fatalf("a missing log must be created in append mode, flags=%b", flags)
	}
}
