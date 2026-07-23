package main

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestParseRange(t *testing.T) {
	tests := []struct {
		name    string
		spec    string
		wantMin int
		wantMax int
		wantErr bool
	}{
		{"valid", "9000-9100", 9000, 9100, false},
		{"single port", "8080-8080", 8080, 8080, false},
		{"spaces", " 7000 - 7002 ", 7000, 7002, false},
		{"missing dash", "9000", 0, 0, true},
		{"too many parts", "1-2-3", 0, 0, true},
		{"start after end", "9100-9000", 0, 0, true},
		{"out of bounds", "0-9000", 0, 0, true},
		{"not a number", "abc-9000", 0, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			min, max, err := ParseRange(tt.spec)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if min != tt.wantMin || max != tt.wantMax {
				t.Fatalf("got %d-%d, want %d-%d", min, max, tt.wantMin, tt.wantMax)
			}
		})
	}
}

func TestAllocateSkipsBusyAndReserved(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	now := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	a := &Allocator{
		path:  path,
		min:   9000,
		max:   9003,
		lease: time.Minute,
		now:   func() time.Time { return now },
		probe: func(port int) error {
			if port == 9000 {
				return errors.New("busy")
			}
			return nil
		},
	}
	first, err := a.Allocate()
	if err != nil {
		t.Fatalf("first allocate: %v", err)
	}
	if first.Port != 9001 {
		t.Fatalf("got port %d, want 9001", first.Port)
	}
	second, err := a.Allocate()
	if err != nil {
		t.Fatalf("second allocate: %v", err)
	}
	if second.Port != 9002 {
		t.Fatalf("got port %d, want 9002", second.Port)
	}
	reloaded, err := NewAllocator(path, 9000, 9003, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	reloaded.now = func() time.Time { return now }
	list, err := reloaded.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("got %d reservations, want 2", len(list))
	}
}

func TestExpiredLeasesAreReused(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	now := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	a := &Allocator{
		path:  path,
		min:   9000,
		max:   9000,
		lease: time.Minute,
		now:   func() time.Time { return now },
		probe: func(int) error { return nil },
	}
	if _, err := a.Allocate(); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Minute)
	a.now = func() time.Time { return now }
	got, err := a.Allocate()
	if err != nil {
		t.Fatalf("allocate after expiry: %v", err)
	}
	if got.Port != 9000 {
		t.Fatalf("got %d, want 9000", got.Port)
	}
}

func TestAllocateNoPorts(t *testing.T) {
	a := &Allocator{
		path:  filepath.Join(t.TempDir(), "state.json"),
		min:   9000,
		max:   9000,
		lease: time.Minute,
		now:   time.Now,
		probe: func(int) error { return errors.New("busy") },
	}
	if _, err := a.Allocate(); !errors.Is(err, ErrNoPorts) {
		t.Fatalf("got %v, want ErrNoPorts", err)
	}
}
