// Package sandbox runs challenges in throwaway containers.
//
// A challenge is code from a stranger, run as root inside its container. The settings in Start are
// what keep it there. They are the same for every challenge and cannot be changed by one.
package sandbox

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/containerd/errdefs"
	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"

	"github.com/akassharjun/mockoutages/internal/challenge"
)

const (
	// Image is built from images/base. The Docker API never downloads it, so nobody can publish
	// a replacement under the same name.
	Image = "mockoutages-base:latest"
	// KubernetesImage is built from images/kubernetes, on top of Image.
	KubernetesImage = "mockoutages-kubernetes:latest"

	SetupLimit = 60 * time.Second
	CheckLimit = 45 * time.Second
	maxOutput  = 64 << 10
	maxDisk    = 1 << 30 // files that exist
	maxWritten = 4 << 30 // everything ever written
	maxMemory  = 512 << 20
	maxPIDs    = 256
	label      = "mockoutages.role"
)

var capabilities = []string{
	"CHOWN", "DAC_OVERRIDE", "FOWNER", "KILL", "SETGID", "SETUID",
	"SYS_PTRACE", // lets ss, lsof and strace look at other users' processes
}

// imageFor picks the image by topic. It changes which programs are installed, never the isolation.
func imageFor(topic string) string {
	if topic == "kubernetes" {
		return KubernetesImage
	}
	return Image
}

// ErrDisk means that guard removed the container.
var ErrDisk = errors.New("this machine was removed to protect your disk (the limit is 1 GB), press Reset for a new one")

type Sandbox struct {
	docker *client.Client
	role   string
	full   sync.Map // IDs of containers that guard removed
}

// New connects to Docker. Containers carry role as a label, so that Clean in one program does not
// remove the containers of another.
func New(ctx context.Context, role string) (*Sandbox, error) {
	docker, err := client.New(client.FromEnv)
	if err != nil {
		return nil, err
	}
	if _, err := docker.Ping(ctx, client.PingOptions{}); err != nil {
		return nil, fmt.Errorf("cannot reach Docker, is it running? %w", err)
	}
	for _, image := range []string{Image, KubernetesImage} {
		if _, err := docker.ImageInspect(ctx, image); err != nil {
			return nil, fmt.Errorf("the image %s is missing, run ./start.sh once: %w", image, err)
		}
	}
	return &Sandbox{docker: docker, role: role}, nil
}

// Start creates a container, breaks it with the challenge's setup.sh and returns its ID.
func (s *Sandbox) Start(ctx context.Context, c *challenge.Challenge) (id string, err error) {
	pids, useInit := int64(maxPIDs), true
	created, err := s.docker.ContainerCreate(ctx, client.ContainerCreateOptions{
		Name: "mockoutages-" + c.ID + "-" + strings.ToLower(rand.Text()[:6]),
		Config: &container.Config{
			Image:    imageFor(c.Topic),
			Hostname: "oncall",
			Cmd:      []string{"sleep", "infinity"},
			Labels:   map[string]string{label: s.role},
		},
		HostConfig: &container.HostConfig{
			NetworkMode:  "none",
			IpcMode:      container.IPCModePrivate,
			CgroupnsMode: container.CgroupnsModePrivate,
			CapDrop:      []string{"ALL"},
			CapAdd:       capabilities,
			SecurityOpt:  []string{"no-new-privileges"},
			Tmpfs:        map[string]string{"/logs": "size=64m,nr_inodes=4096"},
			LogConfig:    container.LogConfig{Type: "none"},
			Init:         &useInit,
			Resources: container.Resources{
				Memory:     maxMemory,
				MemorySwap: maxMemory, // the same value as Memory means no swap
				NanoCPUs:   1e9,
				PidsLimit:  &pids,
			},
		},
	})
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			s.Remove(created.ID)
		}
	}()
	files, err := c.Archive()
	if err != nil {
		return "", err
	}
	if _, err := s.docker.ContainerStart(ctx, created.ID, client.ContainerStartOptions{}); err != nil {
		return "", err
	}
	if err := s.verify(ctx, created.ID); err != nil {
		return "", err
	}
	go s.guard(created.ID)
	if _, err := s.docker.CopyToContainer(ctx, created.ID, client.CopyToContainerOptions{DestinationPath: "/", Content: files}); err != nil {
		return "", fmt.Errorf("copying files: %w", err)
	}
	res, err := s.Run(ctx, created.ID, c.Setup, SetupLimit)
	if err != nil {
		return "", fmt.Errorf("setup.sh: %w", err)
	}
	if res.ExitCode != 0 {
		return "", fmt.Errorf("setup.sh failed with status %d: %s", res.ExitCode, res.Output)
	}
	return created.ID, nil
}

// Docker can ignore a setting it does not support, with only a warning. So verify asks the container
// itself, before anything from the challenge is in it. Each script prints one line.
var proofs = []struct{ name, script, want string }{
	{"no network", `ip -o link show up | grep -vc ' lo: '`, "0"},
	// CHOWN 0, DAC_OVERRIDE 1, FOWNER 3, KILL 5, SETGID 6, SETUID 7, SYS_PTRACE 19
	{"few capabilities", `awk '/^CapBnd:/ {print $2}' /proc/self/status`, "00000000000800eb"},
	{"no new privileges", `awk '/^NoNewPrivs:/ {print $2}' /proc/self/status`, "1"},
	{"a seccomp filter", `awk '/^Seccomp:/ {print $2}' /proc/self/status`, "2"},
	// The second path is for cgroup v1.
	{"a memory limit", `cd /sys/fs/cgroup; cat memory.max 2>/dev/null || cat memory/memory.limit_in_bytes || echo none`, strconv.Itoa(maxMemory)},
	{"a process limit", `cd /sys/fs/cgroup; cat pids.max 2>/dev/null || cat pids/pids.max || echo none`, strconv.Itoa(maxPIDs)},
}

func (s *Sandbox) verify(ctx context.Context, id string) error {
	var script strings.Builder
	for _, p := range proofs {
		fmt.Fprintf(&script, "(%s) 2>/dev/null\n", p.script)
	}
	res, err := s.Run(ctx, id, script.String(), 10*time.Second)
	if err != nil {
		return fmt.Errorf("checking the isolation: %w", err)
	}
	got := strings.Split(res.Output, "\n")
	if len(got) != len(proofs) {
		return fmt.Errorf("checking the isolation: unexpected answer %q", res.Output)
	}
	var missing []string
	for i, p := range proofs {
		if got[i] != p.want {
			missing = append(missing, fmt.Sprintf("%s (got %q, want %q)", p.name, got[i], p.want))
		}
	}
	if missing != nil {
		return fmt.Errorf("not started, because your Docker does not give the container %s", strings.Join(missing, ", "))
	}
	return nil
}

var errUncountable = errors.New("its files cannot be counted")

// guard removes the container when it uses too much of the disk, or when that cannot be measured. Most
// Docker setups cannot limit the disk themselves. It ends with the container.
func (s *Sandbox) guard(id string) {
	failures := 0
	for range time.Tick(2 * time.Second) {
		err := s.checkDisk(id)
		if errdefs.IsNotFound(err) {
			return
		}
		if err == nil {
			failures = 0
			continue
		}
		// Docker itself may have a short problem. The incident causes the other errors.
		if failures++; failures < 3 && !errors.Is(err, errUncountable) && !errors.Is(err, ErrDisk) {
			continue
		}
		s.full.Store(id, true)
		log.Printf("removing the container of an incident: %v", err)
		if err := s.Remove(id); err != nil {
			log.Printf("could not remove it, trying again: %v", err)
			continue
		}
		return
	}
}

func (s *Sandbox) checkDisk(id string) error {
	// This one is quick, also when counting the files is not.
	written, err := s.written(id)
	if err != nil {
		return err
	}
	if written > maxWritten {
		return ErrDisk
	}
	stored, err := s.stored(id)
	if err != nil {
		return err
	}
	if stored > maxDisk {
		return ErrDisk
	}
	return nil
}

// written returns how much the container has written to the disk so far. That includes files that are
// deleted but still open. It is zero if Docker does not count this, as rootless Docker may not.
func (s *Sandbox) written(id string) (total uint64, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := s.docker.ContainerStats(ctx, id, client.ContainerStatsOptions{})
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	var stats container.StatsResponse
	if err := json.NewDecoder(res.Body).Decode(&stats); err != nil {
		return 0, err
	}
	for _, e := range stats.BlkioStats.IoServiceBytesRecursive {
		if strings.EqualFold(e.Op, "write") {
			total += e.Value
		}
	}
	return total, nil
}

// stored returns the size of the container's files.
func (s *Sandbox) stored(id string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	info, err := s.docker.ContainerInspect(ctx, id, client.ContainerInspectOptions{Size: true})
	if ctx.Err() != nil {
		return 0, errUncountable
	}
	if err != nil {
		return 0, err
	}
	if size := info.Container.SizeRw; size != nil && *size >= 0 {
		return *size, nil
	}
	return 0, errUncountable // Docker answers -1, for example for very deep folders
}

type Result struct {
	ExitCode int
	Output   string
}

// The script arrives on stdin, so its text is on no command line (where pkill -f would match it)
// and in no file. The commands it runs get an empty stdin.
const runner = `script=$(cat); exec </dev/null; eval "$script"`

// Run executes a bash script as root in the container.
func (s *Sandbox) Run(ctx context.Context, id, script string, limit time.Duration) (Result, error) {
	res, err := s.run(ctx, id, script, limit)
	if _, full := s.full.Load(id); full && err != nil {
		err = ErrDisk
	}
	return res, err
}

func (s *Sandbox) run(ctx context.Context, id, script string, limit time.Duration) (Result, error) {
	// The extra time lets timeout inside the container act first.
	ctx, cancel := context.WithTimeout(ctx, limit+5*time.Second)
	defer cancel()
	seconds := strconv.Itoa(int(limit.Seconds()))
	exec, err := s.docker.ExecCreate(ctx, id, client.ExecCreateOptions{
		Cmd:         []string{"timeout", "-k", "2", seconds, "bash", "-c", runner},
		AttachStdin: true, AttachStdout: true, AttachStderr: true,
	})
	if err != nil {
		return Result{}, err
	}
	conn, err := s.docker.ExecAttach(ctx, exec.ID, client.ExecAttachOptions{})
	if err != nil {
		return Result{}, err
	}
	defer conn.Close()
	// Closing the connection is the only way to interrupt the read below.
	defer context.AfterFunc(ctx, conn.Close)()

	if _, err := io.WriteString(conn.Conn, script); err != nil {
		return Result{}, err
	}
	if err := conn.CloseWrite(); err != nil {
		return Result{}, err
	}
	var out limitedBuffer
	_, err = stdcopy.StdCopy(&out, &out, conn.Reader)
	if ctx.Err() != nil {
		return Result{}, fmt.Errorf("did not finish within %s seconds", seconds)
	}
	if err != nil {
		return Result{}, err
	}
	info, err := s.docker.ExecInspect(ctx, exec.ID, client.ExecInspectOptions{})
	if err != nil {
		return Result{}, err
	}
	if info.ExitCode == 124 || info.ExitCode == 137 {
		return Result{}, fmt.Errorf("did not finish within %s seconds", seconds)
	}
	return Result{info.ExitCode, strings.TrimSpace(out.String())}, nil
}

// History returns what was typed in the container's shells and in psql, with times. An incident runs
// as root and could forge it, so use it only for the learner's own report.
func (s *Sandbox) History(ctx context.Context, id string) (string, error) {
	res, err := s.Run(ctx, id, `tail -c 20000 /root/.bash_history; echo
grep -h -A20 'LOG:  statement: ' /var/log/postgresql/*.log | tail -c 40000`, 5*time.Second)
	return res.Output, err
}

// limitedBuffer keeps the first maxOutput bytes and drops the rest.
type limitedBuffer struct{ bytes.Buffer }

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := maxOutput - b.Len(); room > 0 {
		b.Buffer.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

// Shell is an interactive bash in the container.
type Shell struct {
	s       *Sandbox
	conn    client.HijackedResponse
	id      string
	execID  string
	pidFile string
}

func (s *Sandbox) Shell(ctx context.Context, id string, cols, rows uint) (*Shell, error) {
	pidFile := "/run/mockoutages-shell-" + rand.Text()
	size := client.ConsoleSize{Height: rows, Width: cols}
	exec, err := s.docker.ExecCreate(ctx, id, client.ExecCreateOptions{
		Cmd: []string{"sh", "-c", `echo $$ > "$1"; exec bash`, "sh", pidFile},
		Env: []string{
			"TERM=xterm-256color", "HOME=/root",
			// For History: bash saves each command with its time, and psql asks Postgres to log it.
			"PROMPT_COMMAND=history -a", "HISTTIMEFORMAT=%H:%M:%S ", "PSQLRC=/usr/local/share/psqlrc",
		},
		WorkingDir:  "/root",
		TTY:         true,
		ConsoleSize: size,
		AttachStdin: true, AttachStdout: true, AttachStderr: true,
	})
	if err != nil {
		return nil, err
	}
	conn, err := s.docker.ExecAttach(ctx, exec.ID, client.ExecAttachOptions{TTY: true, ConsoleSize: size})
	if err != nil {
		return nil, err
	}
	return &Shell{s, conn.HijackedResponse, id, exec.ID, pidFile}, nil
}

func (sh *Shell) Read(p []byte) (int, error)  { return sh.conn.Reader.Read(p) }
func (sh *Shell) Write(p []byte) (int, error) { return sh.conn.Conn.Write(p) }

func (sh *Shell) Resize(ctx context.Context, cols, rows uint) error {
	_, err := sh.s.docker.ExecResize(ctx, sh.execID, client.ExecResizeOptions{Height: rows, Width: cols})
	return err
}

// Close ends the shell. Docker keeps an exec running when its connection closes, so bash gets the
// hangup signal a real terminal would send.
func (sh *Shell) Close() {
	sh.conn.Close()
	hangup := fmt.Sprintf(`kill -HUP "$(cat %[1]s)"; rm -f %[1]s`, sh.pidFile)
	// An error means that the container is already gone, and the shell with it.
	_, _ = sh.s.Run(context.Background(), sh.id, hangup, 5*time.Second)
}

// Remove deletes a container. It works during shutdown, so it takes no context.
func (s *Sandbox) Remove(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, err := s.docker.ContainerRemove(ctx, id, client.ContainerRemoveOptions{Force: true, RemoveVolumes: true})
	if errdefs.IsNotFound(err) {
		return nil // guard was faster
	}
	return err
}

func (s *Sandbox) list(ctx context.Context) ([]container.Summary, error) {
	list, err := s.docker.ContainerList(ctx, client.ContainerListOptions{
		All:     true,
		Filters: make(client.Filters).Add("label", label+"="+s.role),
	})
	return list.Items, err
}

// Count returns how many containers this role has.
func (s *Sandbox) Count(ctx context.Context) (int, error) {
	items, err := s.list(ctx)
	return len(items), err
}

// Clean removes containers that an earlier run with the same role left behind.
func (s *Sandbox) Clean(ctx context.Context) error {
	items, err := s.list(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, c := range items {
		errs = append(errs, s.Remove(c.ID))
	}
	return errors.Join(errs...)
}
