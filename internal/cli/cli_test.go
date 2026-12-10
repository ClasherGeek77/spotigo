package cli

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/ClasherGeek77/spotigo/internal/config"
)

// homeFixture points the home directory at a temporary folder so no test touches the real ~/.spotigo.
func homeFixture(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
}

// execute runs a command line and returns its exit code and what it printed.
func execute(args ...string) (int, string, string) {
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestVersionNeedsNoConfig(t *testing.T) {
	homeFixture(t)
	code, out, _ := execute("version")
	if code != ExitOK {
		t.Fatalf("exit code = %d", code)
	}
	if !strings.HasPrefix(out, "spotigo ") {
		t.Fatalf("unexpected version output %q", out)
	}
}

func TestUnknownCommandPrintsUsageAndExitsWithUsageCode(t *testing.T) {
	homeFixture(t)
	code, _, errOut := execute("frobnicate")
	if code != ExitUsage {
		t.Fatalf("exit code = %d, want %d", code, ExitUsage)
	}
	if !strings.Contains(errOut, "unknown command") || !strings.Contains(errOut, "usage:") {
		t.Fatalf("stderr should explain and show usage, got %q", errOut)
	}
}

func TestUsageListsEveryCommand(t *testing.T) {
	usage := Usage()
	for _, entry := range commands() {
		if !strings.Contains(usage, "spotigo "+entry.name) {
			t.Errorf("usage does not mention %q", entry.name)
		}
	}
}

func TestHelpPrintsUsage(t *testing.T) {
	homeFixture(t)
	code, out, _ := execute("help")
	if code != ExitOK || out != Usage() {
		t.Fatalf("help should print the usage, got code=%d out=%q", code, out)
	}
}

func TestUAPrintsTheSpoofedAgentFromConfig(t *testing.T) {
	homeFixture(t)
	cfg, err := config.Default()
	if err != nil {
		t.Fatal(err)
	}
	cfg.SpoofChromeMajor = 171
	cfg.DisableAutoUA = true
	err = config.Save(cfg)
	if err != nil {
		t.Fatal(err)
	}
	code, out, _ := execute("ua")
	if code != ExitOK {
		t.Fatalf("exit code = %d", code)
	}
	if !strings.Contains(out, "Chrome/171.0.0.0") {
		t.Fatalf("ua output %q does not use the configured major", out)
	}
}

func TestUpgradeUAWithExplicitVersionSavesIt(t *testing.T) {
	homeFixture(t)
	code, out, _ := execute("upgrade-ua", "-version", "162.0.1.2")
	if code != ExitOK {
		t.Fatalf("exit code = %d", code)
	}
	if !strings.Contains(out, "-> 162") {
		t.Fatalf("output %q should report the new major", out)
	}
	saved, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if saved.SpoofChromeMajor != 162 || saved.SpoofChromeFull != "162.0.1.2" {
		t.Fatalf("config not updated: %+v", saved)
	}
}

func TestUpgradeUARejectsBadVersion(t *testing.T) {
	homeFixture(t)
	code, _, errOut := execute("upgrade-ua", "-version", "garbage")
	if code != ExitError {
		t.Fatalf("exit code = %d, want %d", code, ExitError)
	}
	if !strings.Contains(errOut, "bad version") {
		t.Fatalf("stderr = %q", errOut)
	}
}

func TestCheckWaitParsing(t *testing.T) {
	cases := []struct {
		arguments []string
		want      time.Duration
	}{
		{arguments: nil, want: defaultCheckWait},
		{arguments: []string{"25"}, want: 25 * time.Second},
		{arguments: []string{"abc"}, want: defaultCheckWait},
	}
	for _, testCase := range cases {
		got := checkWait(testCase.arguments)
		if got != testCase.want {
			t.Errorf("checkWait(%v) = %v, want %v", testCase.arguments, got, testCase.want)
		}
	}
}
