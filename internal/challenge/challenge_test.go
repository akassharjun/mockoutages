package challenge

import (
	"archive/tar"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const manifest = `title: Port thief
page: The orders app will not start
topic: linux
difficulty: easy
minutes: 10
hints: [Read the log, "Use ` + "`ss`" + `"]
trail:
  - {step: Read the log, seen: 'app\.log'}
  - {step: List the ports, seen: '\bss\b'}
`

const solution = "Kill it.\n\n```\ntail app.log\nss -ltnp    # the PID\n```\n"

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func folder(t *testing.T, name string) string {
	dir := filepath.Join(t.TempDir(), name)
	write(t, dir, "challenge.yaml", manifest)
	write(t, dir, "task.md", "Fix **it**.")
	write(t, dir, "solution.md", solution)
	for _, s := range []string{"setup.sh", "check.sh", "solve.sh"} {
		write(t, dir, s, "true\n")
	}
	write(t, dir, "files/srv/app.py", "print()\n")
	return dir
}

func TestLoad(t *testing.T) {
	c, err := Load(folder(t, "port-thief"))
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != "port-thief" || c.Title != "Port thief" || !strings.Contains(c.Task, "<strong>it</strong>") {
		t.Errorf("unexpected challenge: %+v", c)
	}
	if s := c.Trail[1]; s.Command != "ss -ltnp" || !s.Matches("SS -lt") || s.Matches("less x") {
		t.Errorf("unexpected step: %+v", s)
	}
	r, err := c.Archive()
	if err != nil {
		t.Fatal(err)
	}
	h, err := tar.NewReader(r).Next()
	if err != nil || h.Name != "srv/app.py" || h.Uid != 0 || h.Mode != 0o644 {
		t.Errorf("unexpected archive entry: %+v, %v", h, err)
	}
}

func TestLoadRejects(t *testing.T) {
	tests := map[string]struct {
		id     string
		change func(dir string)
		want   string
	}{
		"extra privilege": {"a", func(d string) { write(t, d, "challenge.yaml", manifest+"privileged: true\n") }, "privileged"},
		"bad difficulty":  {"a", func(d string) { write(t, d, "challenge.yaml", strings.Replace(manifest, "easy", "brutal", 1)) }, "difficulty"},
		"missing script":  {"a", func(d string) { os.Remove(filepath.Join(d, "solve.sh")) }, "solve.sh"},
		"stray file":      {"a", func(d string) { write(t, d, "Dockerfile", "FROM x") }, "unexpected file"},
		"windows endings": {"a", func(d string) { write(t, d, "setup.sh", "true\r\n") }, "line endings"},
		"large file":      {"a", func(d string) { write(t, d, "files/x", strings.Repeat("x", maxFile+1)) }, "1 MB"},
		"link": {"a", func(d string) {
			if err := os.Symlink("/etc/passwd", filepath.Join(d, "files/passwd")); err != nil {
				t.Fatal(err)
			}
		}, "links"},
		"step not in the solution": {"a", func(d string) { write(t, d, "solution.md", "Run ss.\n\n```\ntail app.log\n```\n") }, "solution.md"},
		"broken pattern":           {"a", func(d string) { write(t, d, "challenge.yaml", strings.Replace(manifest, `app\.log`, `app(`, 1)) }, "step 1"},
		"bad folder name":          {"Bad_Name", func(string) {}, "folder name"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := folder(t, tt.id)
			tt.change(dir)
			if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got error %v, want one containing %q", err, tt.want)
			}
		})
	}
}

func TestTaskCannotCarryScript(t *testing.T) {
	dir := folder(t, "a")
	write(t, dir, "task.md", "<script>alert(1)</script>\n\n[x](javascript:alert(1)) <img src=x onerror=alert(1)>")
	c, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"<script", "javascript:", "onerror"} {
		if strings.Contains(c.Task, bad) {
			t.Errorf("task HTML contains %q: %s", bad, c.Task)
		}
	}
}
