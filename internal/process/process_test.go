package process

import "testing"

const profileFixture = "/Users/test/.spotigo/profile"

// psFixture mimics `ps -axo pid=,command=` with one main Chrome, its helpers and unrelated processes.
const psFixture = `  100 /usr/sbin/cfprefsd agent
  200 /Applications/Other.app/Contents/MacOS/Other --user-data-dir=/Users/test/.other/profile
  300 /Users/test/Applications/Spotigo.app/Contents/MacOS/Google Chrome --app=https://open.spotify.com/ ` +
	`--user-data-dir=/Users/test/.spotigo/profile --window-size=1100,760
  301 /Users/test/Applications/Spotigo.app/.../Google Chrome Helper --type=renderer ` +
	`--user-data-dir=/Users/test/.spotigo/profile
  302 /Users/test/Applications/Spotigo.app/.../Google Chrome Helper --type=gpu-process ` +
	`--user-data-dir=/Users/test/.spotigo/profile
`

func TestFindProfileOwnerPicksTheMainProcess(t *testing.T) {
	got := FindProfileOwner(psFixture, profileFixture)
	if got != 300 {
		t.Fatalf("pid = %d, want 300 (the main Chrome, not a helper)", got)
	}
}

func TestFindProfileOwnerIgnoresOtherProfiles(t *testing.T) {
	got := FindProfileOwner(psFixture, "/Users/test/.nothing/profile")
	if got != 0 {
		t.Fatalf("pid = %d, want 0 for an unknown profile", got)
	}
}

func TestFindProfileOwnerOnlyHelpersMeansNotRunning(t *testing.T) {
	helpersOnly := "  301 Chrome Helper --type=renderer --user-data-dir=" + profileFixture + "\n"
	got := FindProfileOwner(helpersOnly, profileFixture)
	if got != 0 {
		t.Fatalf("pid = %d, want 0 when only helpers are left", got)
	}
}

func TestFindProfileOwnerEmptyListing(t *testing.T) {
	got := FindProfileOwner("", profileFixture)
	if got != 0 {
		t.Fatalf("pid = %d, want 0", got)
	}
}
