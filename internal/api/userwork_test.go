package api

import (
	"context"
	"testing"
)

// Deleting an account stops the background work running for it, and only
// for it (#362).
func TestStopUserWork(t *testing.T) {
	s := &Server{}
	a, doneA := s.forUser(context.Background(), 1)
	defer doneA()
	b, doneB := s.forUser(context.Background(), 1)
	defer doneB()
	other, doneOther := s.forUser(context.Background(), 2)
	defer doneOther()

	if n := s.stopUserWork(1); n != 2 {
		t.Fatalf("stopped %d tasks, want 2", n)
	}
	if a.Err() == nil || b.Err() == nil {
		t.Error("user 1's work is still running")
	}
	if other.Err() != nil {
		t.Error("user 2's work was stopped too")
	}
	// Work that already ended leaves nothing behind.
	doneOther()
	if len(s.work.m) != 0 {
		t.Errorf("registry not empty: %v", s.work.m)
	}
}
