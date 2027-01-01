package progress

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreSurvivesReopening(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "progress.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetNote("a", "too early"); err == nil {
		t.Error("a note was accepted for an unsolved incident")
	}
	solved := Entry{SolvedAt: time.Now(), Seconds: 420, Hints: 2, Missed: []Step{{Text: "List the ports", Command: "ss -ltnp"}}}
	for _, err := range []error{s.Solve("a", solved), s.SetNote("a", "port was taken"), s.Solve("a", Entry{SolvedAt: time.Now(), Seconds: 500, Hints: 2})} {
		if err != nil {
			t.Fatal(err)
		}
	}
	if s, err = Open(path); err != nil {
		t.Fatal(err)
	}
	if e := s.All()["a"]; e.Seconds != 500 || e.Best != 420 || e.Tries != 2 || len(e.Missed) != 0 || e.Note != "port was taken" {
		t.Errorf("unexpected entry: %+v", e)
	}
}

func TestDamagedFileIsLeftAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	if err := os.WriteFile(path, []byte(`{"a": {"min`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil {
		t.Fatal("a damaged file was accepted")
	}
	if data, _ := os.ReadFile(path); string(data) != `{"a": {"min` {
		t.Errorf("the file was changed to %q", data)
	}
}
