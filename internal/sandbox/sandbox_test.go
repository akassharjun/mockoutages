//go:build docker

package sandbox

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/containerd/errdefs"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"

	"github.com/akassharjun/mockoutages/internal/challenge"
)

func start(t *testing.T, setup string) (*Sandbox, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "probe")
	files := map[string]string{
		"challenge.yaml":  "title: Probe\npage: A probe for the tests\ntopic: linux\ndifficulty: easy\nminutes: 5\nhints: [a, b]\ntrail: [{step: one, seen: x}, {step: two, seen: x}]\n",
		"task.md":         "x",
		"solution.md":     "```\nx\n```\n",
		"setup.sh":        setup,
		"check.sh":        "true",
		"solve.sh":        "true",
		"files/srv/a.txt": "copied\n",
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c, err := challenge.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(t.Context(), "unit-test")
	if err != nil {
		t.Fatal(err)
	}
	id, err := s.Start(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Remove(id) })
	return s, id
}

func run(t *testing.T, s *Sandbox, id, script string) string {
	t.Helper()
	res, err := s.Run(t.Context(), id, script, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return res.Output
}

func TestIsolation(t *testing.T) {
	t.Parallel()
	s, id := start(t, "true")
	got := map[string]string{}
	for name, script := range map[string]string{
		"interfaces":     "ip -o link show up | grep -vc ' lo: '",
		"routes":         "ip route | wc -l",
		"capabilities":   "grep CapBnd /proc/self/status | cut -f2",
		"no new privs":   "grep NoNewPrivs /proc/self/status | cut -f2",
		"seccomp":        "grep Seccomp: /proc/self/status | cut -f2",
		"memory":         "cat /sys/fs/cgroup/memory.max",
		"swap":           "cat /sys/fs/cgroup/memory.swap.max",
		"processes":      "cat /sys/fs/cgroup/pids.max",
		"cpu":            "cat /sys/fs/cgroup/cpu.max",
		"files on /logs": "df --output=itotal /logs | tail -1 | tr -d ' '",
		"docker socket":  "find / -xdev -name 'docker*.sock' 2>/dev/null | wc -l",
		"mount":          "mount -t tmpfs none /mnt 2>/dev/null && echo allowed || echo refused",
		"files copied":   "cat /srv/a.txt",
		"stdin is empty": "wc -c",
	} {
		got[name] = run(t, s, id, script)
	}
	want := map[string]string{
		"interfaces": "0", "routes": "0",
		// CHOWN 0, DAC_OVERRIDE 1, FOWNER 3, KILL 5, SETGID 6, SETUID 7, SYS_PTRACE 19
		"capabilities": "00000000000800eb",
		"no new privs": "1", "seccomp": "2",
		"memory": "536870912", "swap": "0", "processes": "256", "cpu": "100000 100000",
		"files on /logs": "4096",
		"docker socket":  "0", "mount": "refused", "files copied": "copied", "stdin is empty": "0",
	}
	for name := range want {
		if got[name] != want[name] {
			t.Errorf("%s: got %q, want %q", name, got[name], want[name])
		}
	}
	info, err := s.docker.ContainerInspect(t.Context(), id, client.ContainerInspectOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if h := info.Container.HostConfig; len(info.Container.Mounts) != 0 || len(h.Binds) != 0 || len(h.PortBindings) != 0 || h.Privileged {
		t.Errorf("container has mounts, ports or privileges: %+v", h)
	}
}

// A Docker that ignores our settings would give a container like this one.
func TestWeakContainerIsRefused(t *testing.T) {
	t.Parallel()
	s, err := New(t.Context(), "unit-test")
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.docker.ContainerCreate(t.Context(), client.ContainerCreateOptions{
		Config:     &container.Config{Image: Image, Cmd: []string{"sleep", "60"}, Labels: map[string]string{label: "unit-test"}},
		HostConfig: &container.HostConfig{SecurityOpt: []string{"seccomp=unconfined"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Remove(c.ID) })
	if _, err := s.docker.ContainerStart(t.Context(), c.ID, client.ContainerStartOptions{}); err != nil {
		t.Fatal(err)
	}
	err = s.verify(t.Context(), c.ID)
	if err == nil {
		t.Fatal("a container without isolation was accepted")
	}
	for _, p := range proofs {
		if !strings.Contains(err.Error(), p.name) {
			t.Errorf("does not mention %s: %v", p.name, err)
		}
	}
}

func TestFillingTheDiskEndsTheIncident(t *testing.T) {
	t.Parallel()
	for name, script := range map[string]string{
		"large file":        "head -c 1100M /dev/zero > /fill",
		"deleted open file": "exec 3> /fill; rm /fill; head -c 4200M /dev/zero >&3",
		"uncountable folders": `python3 -c '
import os
for i in range(60):
    os.mkdir("d" * 200)
    os.chdir("d" * 200)'`,
	} {
		t.Run(name, func(t *testing.T) {
			s, id := start(t, "true")
			_, err := s.Run(t.Context(), id, script+"; sleep 40", 50*time.Second)
			if !errors.Is(err, ErrDisk) {
				t.Errorf("got error %v, want ErrDisk", err)
			}
			// Its programs end first, and then Docker deletes its files.
			for range 100 {
				if _, err = s.docker.ContainerInspect(t.Context(), id, client.ContainerInspectOptions{}); errdefs.IsNotFound(err) {
					return
				}
				time.Sleep(100 * time.Millisecond)
			}
			t.Errorf("the container should be gone, got %v", err)
		})
	}
}

func TestRunStopsScriptsThatNeverEnd(t *testing.T) {
	t.Parallel()
	s, id := start(t, "true")
	for name, script := range map[string]string{
		"endless":         "sleep 100",
		"ignores signals": "trap '' TERM; while :; do sleep 1; done",
	} {
		begin := time.Now()
		_, err := s.Run(t.Context(), id, script, time.Second)
		if err == nil || !strings.Contains(err.Error(), "did not finish") || time.Since(begin) > 10*time.Second {
			t.Errorf("%s: got error %v after %v", name, err, time.Since(begin))
		}
	}
	if out := run(t, s, id, "head -c 100000 /dev/zero | tr '\\0' x"); len(out) != maxOutput {
		t.Errorf("output is %d bytes, want it cut at %d", len(out), maxOutput)
	}
}

func TestHistoryHoldsWhatWasTyped(t *testing.T) {
	t.Parallel()
	s, id := start(t, "start-postgres")
	sh, err := s.Shell(t.Context(), id, 200, 40)
	if err != nil {
		t.Fatal(err)
	}
	defer sh.Close()
	go io.Copy(io.Discard, sh)
	// Without a size, redis-cli asks the terminal for it, and nobody here answers.
	if err := sh.Resize(t.Context(), 200, 40); err != nil {
		t.Fatal(err)
	}
	// An app that reaches Postgres from the same shell must not be recorded, and must not break.
	app := `python3 -c "import psycopg2; psycopg2.connect('dbname=shop').cursor().execute('select 1111')" && touch /tmp/app-ok`
	for _, line := range []string{"df -i /logs", app, "redis-cli", "info memory", "quit", "psql shop", "select 2222;", "\\d pg_class"} {
		if _, err := sh.Write([]byte(line + "\r")); err != nil {
			t.Fatal(err)
		}
		time.Sleep(700 * time.Millisecond)
	}
	got, err := s.History(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"\ndf -i /logs", "statement: select 2222;", "pg_index", "\ninfo memory"} {
		if !strings.Contains(got, want) {
			t.Errorf("history does not hold %q: %s", want, got)
		}
	}
	if strings.Contains(got, "statement: select 1111") || run(t, s, id, "ls /tmp/app-ok") != "/tmp/app-ok" {
		t.Errorf("the app was recorded or failed: %s", got)
	}
}

func TestClosingAShellEndsItsPrograms(t *testing.T) {
	t.Parallel()
	s, id := start(t, "nohup sleep 7777 >/dev/null 2>&1 &")
	sh, err := s.Shell(t.Context(), id, 91, 33)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sh.Write([]byte("stty size; sleep 8888\n")); err != nil {
		t.Fatal(err)
	}
	var seen strings.Builder
	buf := make([]byte, 4096)
	for !strings.Contains(seen.String(), "33 91") {
		n, err := sh.Read(buf)
		if err != nil {
			t.Fatalf("%v after %q", err, seen.String())
		}
		seen.Write(buf[:n])
	}
	time.Sleep(300 * time.Millisecond)
	if n := run(t, s, id, "pgrep -cx sleep"); n != "3" { // the container's own, the setup's, the shell's
		t.Fatalf("%s sleeps before closing, want 3", n)
	}
	sh.Close()
	time.Sleep(300 * time.Millisecond)
	if out := run(t, s, id, "pgrep -fc 'sleep 8888'; pgrep -fc 'sleep 7777'; ls /run | grep -c mockoutages-shell"); out != "0\n1\n0" {
		t.Errorf("after closing: %q, want the shell's program gone and the setup's alive", out)
	}
}
