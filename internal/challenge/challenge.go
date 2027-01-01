// Package challenge reads challenge folders. They are written by contributors, so everything in
// them is treated as untrusted: unknown settings, links and oversized files are errors.
package challenge

import (
	"archive/tar"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"gopkg.in/yaml.v3"
)

const (
	maxFile  = 1 << 20
	maxTotal = 5 << 20
)

// Difficulties, easiest first.
var Difficulties = []string{"easy", "medium", "hard"}

var (
	idPattern    = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	topicPattern = regexp.MustCompile(`^[a-z][a-z0-9 ]{1,23}$`)
	textFiles    = []string{"challenge.yaml", "task.md", "solution.md", "setup.sh", "check.sh", "solve.sh"}
)

// Manifest is challenge.yaml. Do not add a field that changes how the container is isolated.
type Manifest struct {
	Title      string   `yaml:"title"`
	Page       string   `yaml:"page"`
	Topic      string   `yaml:"topic"`
	Difficulty string   `yaml:"difficulty"`
	Minutes    int      `yaml:"minutes"`
	Hints      []string `yaml:"hints"`
	Trail      []Step   `yaml:"trail"`
}

// Step is one thing a good investigation does. The report after an incident says which ones the
// learner took, by looking for Seen in the commands they ran.
type Step struct {
	Text    string `yaml:"step"`
	Seen    string `yaml:"seen"` // regular expression, upper and lower case are the same
	Command string `yaml:"-"`    // the example in solution.md
	pattern *regexp.Regexp
}

func (s Step) Matches(command string) bool { return s.pattern.MatchString(command) }

type Challenge struct {
	ID string
	Manifest
	Task, Solution      string // HTML
	Setup, Check, Solve string // bash
	files               []file
}

type file struct {
	path string // relative to the container's root
	mode int64
	data []byte
}

// LoadAll reads every folder in root. It reports all broken challenges, not only the first.
func LoadAll(root string) ([]*Challenge, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var all []*Challenge
	var errs []error
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		c, err := Load(filepath.Join(root, e.Name()))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", e.Name(), err))
			continue
		}
		all = append(all, c)
	}
	if len(errs) == 0 && len(all) == 0 {
		errs = append(errs, fmt.Errorf("no challenges in %s", root))
	}
	slices.SortFunc(all, func(a, b *Challenge) int {
		if d := slices.Index(Difficulties, a.Difficulty) - slices.Index(Difficulties, b.Difficulty); d != 0 {
			return d
		}
		if d := a.Minutes - b.Minutes; d != 0 {
			return d
		}
		return strings.Compare(a.Title, b.Title)
	})
	return all, errors.Join(errs...)
}

// Load reads one challenge folder completely, so later use cannot see a changed file.
func Load(dir string) (*Challenge, error) {
	c := &Challenge{ID: filepath.Base(dir)}
	if !idPattern.MatchString(c.ID) || len(c.ID) > 40 {
		return nil, errors.New("the folder name must be lowercase words joined by hyphens, at most 40 characters")
	}
	if info, err := os.Lstat(dir); err != nil {
		return nil, err
	} else if !info.IsDir() {
		return nil, errors.New("is not a folder")
	}

	text := map[string]string{}
	total := 0
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s: links and special files are not allowed", rel)
		}
		if d.Name() == ".DS_Store" {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Size() > maxFile {
			return fmt.Errorf("%s: larger than 1 MB", rel)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if total += len(data); total > maxTotal {
			return errors.New("the folder is larger than 5 MB")
		}
		if inside, ok := strings.CutPrefix(rel, "files/"); ok {
			mode := int64(0o644)
			if info.Mode()&0o100 != 0 {
				mode = 0o755
			}
			c.files = append(c.files, file{inside, mode, data})
			return nil
		}
		if !slices.Contains(textFiles, rel) {
			return fmt.Errorf("%s: unexpected file (put files for the container in files/)", rel)
		}
		if bytes.ContainsRune(data, '\r') {
			return fmt.Errorf("%s: has Windows line endings", rel)
		}
		text[rel] = string(data)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, name := range textFiles {
		if strings.TrimSpace(text[name]) == "" {
			return nil, fmt.Errorf("%s is missing or empty", name)
		}
	}

	dec := yaml.NewDecoder(strings.NewReader(text["challenge.yaml"]))
	dec.KnownFields(true)
	if err := dec.Decode(&c.Manifest); err != nil {
		return nil, fmt.Errorf("challenge.yaml: %w", err)
	}
	if err := c.Manifest.validate(); err != nil {
		return nil, fmt.Errorf("challenge.yaml: %w", err)
	}
	if err := c.Manifest.findCommands(text["solution.md"]); err != nil {
		return nil, err
	}
	c.Setup, c.Check, c.Solve = text["setup.sh"], text["check.sh"], text["solve.sh"]
	if c.Task, err = render(text["task.md"]); err != nil {
		return nil, fmt.Errorf("task.md: %w", err)
	}
	if c.Solution, err = render(text["solution.md"]); err != nil {
		return nil, fmt.Errorf("solution.md: %w", err)
	}
	return c, nil
}

func (m Manifest) validate() error {
	length := func(s string) int { return len([]rune(strings.TrimSpace(s))) }
	switch {
	case length(m.Title) < 3 || length(m.Title) > 40:
		return errors.New("title must be 3 to 40 characters")
	case length(m.Page) < 10 || length(m.Page) > 80:
		return errors.New("page must be 10 to 80 characters: the alert a person on call would get")
	case !topicPattern.MatchString(m.Topic):
		return errors.New("topic must be a short lowercase word, such as linux or networking")
	case !slices.Contains(Difficulties, m.Difficulty):
		return errors.New("difficulty must be easy, medium or hard")
	case m.Minutes < 5 || m.Minutes > 120:
		return errors.New("minutes must be between 5 and 120")
	case len(m.Hints) < 2 || len(m.Hints) > 5:
		return errors.New("give 2 to 5 hints, each more specific than the last")
	case len(m.Trail) < 2 || len(m.Trail) > 6:
		return errors.New("give a trail of 2 to 6 steps that a good investigation takes")
	}
	for i, h := range m.Hints {
		if length(h) == 0 || length(h) > 400 {
			return fmt.Errorf("hint %d must be 1 to 400 characters", i+1)
		}
	}
	for i, s := range m.Trail {
		if length(s.Text) < 3 || length(s.Text) > 80 {
			return fmt.Errorf("trail step %d must be 3 to 80 characters", i+1)
		}
		pattern, err := regexp.Compile("(?i)" + s.Seen)
		if err != nil || s.Seen == "" {
			return fmt.Errorf("trail step %d needs a valid regular expression in seen: %w", i+1, err)
		}
		m.Trail[i].pattern = pattern
	}
	return nil
}

var comment = regexp.MustCompile(`\s+(#|--) .*$`)

// findCommands gives every step its example from a code block in solution.md. It also proves that
// the step's pattern matches something, and that the solution explains each step.
func (m Manifest) findCommands(solution string) error {
	code := false
	for line := range strings.Lines(solution) {
		if strings.HasPrefix(line, "```") {
			code = !code
			continue
		}
		if !code {
			continue
		}
		command := strings.TrimSpace(comment.ReplaceAllString(strings.TrimSpace(line), ""))
		for i, s := range m.Trail {
			if s.Command == "" && s.Matches(command) {
				m.Trail[i].Command = command
			}
		}
	}
	for i, s := range m.Trail {
		if s.Command == "" {
			return fmt.Errorf("solution.md: no command matches trail step %d, %q", i+1, s.Text)
		}
	}
	return nil
}

// Archive returns files/ as a tar archive for the container's root. Everything belongs to root.
func (c *Challenge) Archive() (io.Reader, error) {
	var buf bytes.Buffer
	w := tar.NewWriter(&buf)
	for _, f := range c.files {
		h := &tar.Header{Typeflag: tar.TypeReg, Name: path.Clean(f.path), Mode: f.mode, Size: int64(len(f.data))}
		if err := w.WriteHeader(h); err != nil {
			return nil, err
		}
		if _, err := w.Write(f.data); err != nil {
			return nil, err
		}
	}
	return &buf, w.Close()
}

// goldmark leaves out raw HTML and javascript: links unless html.WithUnsafe is set. Never set it.
var markdown = goldmark.New(goldmark.WithExtensions(extension.Table))

func render(source string) (string, error) {
	var buf bytes.Buffer
	err := markdown.Convert([]byte(source), &buf)
	return buf.String(), err
}

// HintHTML renders hint i, counted from zero.
func (c *Challenge) HintHTML(i int) (string, error) { return render(c.Hints[i]) }
