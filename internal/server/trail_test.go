package server

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/akassharjun/mockoutages/internal/challenge"
)

func TestSeenSteps(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "probe")
	for name, body := range map[string]string{
		"challenge.yaml": "title: Probe\npage: A probe for the tests\ntopic: linux\ndifficulty: easy\nminutes: 5\nhints: [a, b]\ntrail:\n" +
			"  - {step: Ports, seen: 'ss -l'}\n  - {step: Plan, seen: explain}\n  - {step: Locks, seen: pg_locks}\n",
		"task.md": "x", "setup.sh": "x", "check.sh": "x", "solve.sh": "x",
		"solution.md": "```\nss -ltnp\nexplain select 1;\nselect * from pg_locks;\n```\n",
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c, err := challenge.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	began := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	history := "s -ltnp cut off, without a time\nss -l without a time\n" +
		"#1798804860\nss -ltnp\n" + // 12:01:00
		"#1798804920\nss -ltnp\n" + // again, later
		"2027-01-01 12:03:20.123 UTC [9] root@shop LOG:  statement: EXPLAIN analyze\n\tselect 1;\n" +
		"2027-01-01 12:04:00.000 UTC [9] root@shop ERROR:  relation pg_locks\n"
	if got, want := seenSteps(history, c.Trail, began), map[int]int{0: 60, 1: 200}; !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// The website expects lists, and null is not one.
func TestResultOfAPerfectRunHasLists(t *testing.T) {
	s := &Server{now: time.Now}
	data, err := json.Marshal(s.result(incident{challenge: &challenge.Challenge{}, startedAt: time.Now()}))
	if err != nil || !strings.Contains(string(data), `"events":[],"missed":[]`) {
		t.Errorf("got %s, %v", data, err)
	}
}
