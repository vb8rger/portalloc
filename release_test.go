package main

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestReleaseRemovesReservation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	now := time.Date(2025, 2, 3, 4, 5, 6, 0, time.UTC)
	a := &Allocator{
		path:  path,
		min:   9000,
		max:   9001,
		lease: time.Minute,
		now:   func() time.Time { return now },
		probe: func(int) error { return nil },
	}
	if _, err := a.Allocate(); err != nil {
		t.Fatal(err)
	}
	if err := a.Release(9000); err != nil {
		t.Fatalf("release: %v", err)
	}
	list, err := a.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("got %d reservations, want 0", len(list))
	}
	if err := a.Release(9000); err == nil {
		t.Fatal("expected missing reservation error")
	}
}

func TestReleaseOutsideRange(t *testing.T) {
	a := &Allocator{path: filepath.Join(t.TempDir(), "state.json"), min: 9000, max: 9001}
	if err := a.Release(8999); !errors.Is(err, ErrPortOutOfRange) {
		t.Fatalf("got %v, want ErrPortOutOfRange", err)
	}
}
