// Package progress keeps what the learner has solved, in one JSON file.
package progress

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Entry struct {
	SolvedAt    time.Time `json:"solvedAt"`
	Seconds     int       `json:"seconds"`
	Best        int       `json:"best"` // the fastest try, in seconds
	Tries       int       `json:"tries"`
	Hints       int       `json:"hints"`
	SawSolution bool      `json:"sawSolution"`
	Note        string    `json:"note,omitempty"`
	Events      []Event   `json:"events"`
	Missed      []Step    `json:"missed"`
}

// Event is something that happened while the incident was open. What the learner typed is not kept.
type Event struct {
	Second int    `json:"second"`
	Kind   string `json:"kind"` // step, hint, check, reset or solution
	Text   string `json:"text"`
}

// Step is a part of the investigation that the learner skipped.
type Step struct {
	Text    string `json:"text"`
	Command string `json:"command"`
}

type Store struct {
	path    string
	mu      sync.Mutex
	entries map[string]Entry
}

// Open reads the file. A damaged file is an error, so that it is never overwritten.
func Open(path string) (*Store, error) {
	s := &Store{path: path, entries: map[string]Entry{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &s.entries); err != nil {
		return nil, fmt.Errorf("your progress file is damaged, repair or move it: %s: %w", path, err)
	}
	return s, nil
}

func (s *Store) All() map[string]Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.entries)
}

// Solve records a solved challenge. Solving it again replaces the result and keeps the
// note and the fastest time.
func (s *Store) Solve(id string, e Entry) error {
	return s.update(id, func(old Entry) (Entry, error) {
		e.Note, e.Tries, e.Best = old.Note, old.Tries+1, e.Seconds
		if old.Tries > 0 {
			e.Best = min(e.Best, old.Best)
		}
		return e, nil
	})
}

func (s *Store) SetNote(id, note string) error {
	return s.update(id, func(e Entry) (Entry, error) {
		if e.SolvedAt.IsZero() {
			return e, errors.New("solve the incident before writing down its cause")
		}
		e.Note = note
		return e, nil
	})
}

func (s *Store) update(id string, change func(Entry) (Entry, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := change(s.entries[id])
	if err != nil {
		return err
	}
	next := maps.Clone(s.entries)
	next[id] = e
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	// Write beside the file and rename, so a crash cannot leave half a file.
	if err := os.WriteFile(s.path+".tmp", data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(s.path+".tmp", s.path); err != nil {
		return err
	}
	s.entries = next
	return nil
}
