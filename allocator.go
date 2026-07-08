package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ErrNoPorts        = errors.New("no free ports in range")
	ErrPortOutOfRange = errors.New("port is outside the configured range")
)

type Reservation struct {
	Port      int       `json:"port"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Allocator struct {
	mu    sync.Mutex
	path  string
	min   int
	max   int
	lease time.Duration
	now   func() time.Time
	probe func(int) error
}

type stateFile struct {
	Reservations []Reservation `json:"reservations"`
}

func ParseRange(spec string) (int, int, error) {
	parts := strings.Split(strings.TrimSpace(spec), "-")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("range must look like 9000-9100")
	}
	min, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid start port: %w", err)
	}
	max, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid end port: %w", err)
	}
	if min < 1 || max > 65535 || min > max {
		return 0, 0, fmt.Errorf("range must be within 1-65535 and start <= end")
	}
	return min, max, nil
}

func NewAllocator(path string, min, max int, lease time.Duration) (*Allocator, error) {
	if min < 1 || max > 65535 || min > max {
		return nil, fmt.Errorf("invalid port range %d-%d", min, max)
	}
	if lease <= 0 {
		return nil, fmt.Errorf("lease must be positive")
	}
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("state path is required")
	}
	return &Allocator{path: path, min: min, max: max, lease: lease, now: time.Now, probe: probePort}, nil
}

func (a *Allocator) Allocate() (Reservation, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	state, err := a.loadLocked()
	if err != nil {
		return Reservation{}, err
	}
	reserved := make(map[int]bool, len(state.Reservations))
	for _, r := range state.Reservations {
		reserved[r.Port] = true
	}
	for port := a.min; port <= a.max; port++ {
		if reserved[port] {
			continue
		}
		if err := a.probe(port); err != nil {
			continue
		}
		r := Reservation{Port: port, ExpiresAt: a.now().Add(a.lease).UTC()}
		state.Reservations = append(state.Reservations, r)
		sort.Slice(state.Reservations, func(i, j int) bool {
			return state.Reservations[i].Port < state.Reservations[j].Port
		})
		if err := a.saveLocked(state); err != nil {
			return Reservation{}, err
		}
		return r, nil
	}
	return Reservation{}, ErrNoPorts
}

func (a *Allocator) Release(port int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if port < a.min || port > a.max {
		return ErrPortOutOfRange
	}
	state, err := a.loadLocked()
	if err != nil {
		return err
	}
	kept := state.Reservations[:0]
	found := false
	for _, r := range state.Reservations {
		if r.Port == port {
			found = true
			continue
		}
		kept = append(kept, r)
	}
	if !found {
		return fmt.Errorf("port %d is not reserved", port)
	}
	state.Reservations = kept
	return a.saveLocked(state)
}

func (a *Allocator) List() ([]Reservation, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	state, err := a.loadLocked()
	if err != nil {
		return nil, err
	}
	return state.Reservations, nil
}

func (a *Allocator) loadLocked() (stateFile, error) {
	data, err := os.ReadFile(a.path)
	if errors.Is(err, os.ErrNotExist) {
		return stateFile{}, nil
	}
	if err != nil {
		return stateFile{}, fmt.Errorf("read state: %w", err)
	}
	var state stateFile
	if err := json.Unmarshal(data, &state); err != nil {
		return stateFile{}, fmt.Errorf("parse state: %w", err)
	}
	now := a.now()
	kept := state.Reservations[:0]
	for _, r := range state.Reservations {
		if r.ExpiresAt.After(now) {
			kept = append(kept, r)
		}
	}
	state.Reservations = kept
	return state, nil
}

func (a *Allocator) saveLocked(state stateFile) error {
	if len(state.Reservations) == 0 {
		state.Reservations = []Reservation{}
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	dir := filepath.Dir(a.path)
	if dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create state dir: %w", err)
		}
	}
	tmp := a.path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write temp state: %w", err)
	}
	if err := os.Rename(tmp, a.path); err != nil {
		return fmt.Errorf("replace state: %w", err)
	}
	return nil
}

func probePort(port int) error {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	return ln.Close()
}
