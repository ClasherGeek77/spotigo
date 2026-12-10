package instance

import "testing"

func TestSecondAcquireFailsWhileFirstIsHeld(t *testing.T) {
	dir := t.TempDir()
	first, err := Acquire(dir)
	if err != nil || first == nil {
		t.Fatalf("first acquire must succeed, got lock=%v err=%v", first, err)
	}
	defer first.Release()
	second, err := Acquire(dir)
	if err != nil {
		t.Fatal(err)
	}
	if second != nil {
		second.Release()
		t.Fatal("a second instance must not get the lock")
	}
}

func TestLockCanBeTakenAgainAfterRelease(t *testing.T) {
	dir := t.TempDir()
	first, err := Acquire(dir)
	if err != nil || first == nil {
		t.Fatalf("first acquire must succeed, got lock=%v err=%v", first, err)
	}
	first.Release()
	again, err := Acquire(dir)
	if err != nil || again == nil {
		t.Fatalf("acquire after release must succeed, got lock=%v err=%v", again, err)
	}
	again.Release()
}

func TestReleaseOnNilLockIsSafe(t *testing.T) {
	var lock *Lock
	lock.Release()
}

func TestLocksInDifferentDirectoriesDoNotClash(t *testing.T) {
	first, err := Acquire(t.TempDir())
	if err != nil || first == nil {
		t.Fatalf("lock one: %v %v", first, err)
	}
	defer first.Release()
	second, err := Acquire(t.TempDir())
	if err != nil || second == nil {
		t.Fatalf("lock two: %v %v", second, err)
	}
	second.Release()
}
