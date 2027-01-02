// Package server is the website: static files, a JSON API and the terminal socket.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/akassharjun/mockoutages/internal/challenge"
	"github.com/akassharjun/mockoutages/internal/progress"
	"github.com/akassharjun/mockoutages/internal/sandbox"
)

type Server struct {
	challenges []*challenge.Challenge
	sandbox    *sandbox.Sandbox
	progress   *progress.Store
	now        func() time.Time

	// work is held while a container is created, checked or removed, one at a time.
	work sync.Mutex
	// mu guards active. It is never held during slow work, so pages keep loading.
	mu     sync.Mutex
	active *incident
}

// incident is the challenge being worked on. A reset replaces its container.
type incident struct {
	challenge   *challenge.Challenge
	container   string
	startedAt   time.Time
	hints       int
	sawSolution bool
	solved      bool
	events      []progress.Event
	seen        map[int]int // steps of the trail, and the second each was first taken
}

func New(challenges []*challenge.Challenge, sb *sandbox.Sandbox, store *progress.Store) *Server {
	return &Server{challenges: challenges, sandbox: sb, progress: store, now: time.Now}
}

// Handler serves static files openly, because they are public, and everything else with the token.
func (s *Server) Handler(static fs.FS, token string, port int) http.Handler {
	api := http.NewServeMux()
	api.HandleFunc("GET /api/state", s.state)
	api.HandleFunc("GET /api/challenges/{id}", s.withChallenge(s.detail))
	api.HandleFunc("POST /api/challenges/{id}/prepare", s.withChallenge(s.prepare))
	api.HandleFunc("POST /api/challenges/{id}/start", s.withChallenge(s.start))
	api.HandleFunc("POST /api/challenges/{id}/check", s.withChallenge(s.check))
	api.HandleFunc("POST /api/challenges/{id}/hint", s.withChallenge(s.hint))
	api.HandleFunc("POST /api/challenges/{id}/solution", s.withChallenge(s.solution))
	api.HandleFunc("PUT /api/challenges/{id}/note", s.withChallenge(s.note))
	api.HandleFunc("POST /api/stop", s.stop)
	api.HandleFunc("GET /api/terminal", s.terminal)

	mux := http.NewServeMux()
	mux.Handle("/api/", requireToken(token, api))
	mux.Handle("/", http.FileServerFS(static))
	return protect(port, mux)
}

// Close removes the active container. Call it after the HTTP server has stopped.
func (s *Server) Close() {
	s.work.Lock()
	defer s.work.Unlock()
	if old := s.setActive(nil); old != nil {
		if err := s.sandbox.Remove(old.container); err != nil {
			log.Printf("could not remove the container: %v", err)
		}
	}
}

func (s *Server) setActive(next *incident) (old *incident) {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, s.active = s.active, next
	return old
}

// current returns a copy of the active incident if it belongs to c.
func (s *Server) current(c *challenge.Challenge) (incident, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil || (c != nil && s.active.challenge != c) {
		return incident{}, false
	}
	return *s.active, true
}

// change updates the active incident if it still belongs to c.
func (s *Server) change(c *challenge.Challenge, f func(*incident)) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil || s.active.challenge != c {
		return false
	}
	f(s.active)
	return true
}

func (s *Server) seconds(in incident) int { return int(s.now().Sub(in.startedAt).Seconds()) }

// record adds something to the incident's report. Hold mu, or own the incident.
func (s *Server) record(in *incident, kind, text string) {
	in.events = append(in.events, progress.Event{Second: s.seconds(*in), Kind: kind, Text: text})
}

// look finds out which steps of the trail were taken. Call it while the container still exists. The
// report is a bonus, so a failure is only logged.
func (s *Server) look(ctx context.Context, in incident) map[int]int {
	history, err := s.sandbox.History(ctx, in.container)
	if err != nil {
		log.Printf("could not read the shell history: %v", err)
	}
	seen := seenSteps(history, in.challenge.Trail, in.startedAt)
	for i, second := range in.seen {
		if now, ok := seen[i]; !ok || second < now {
			seen[i] = second
		}
	}
	return seen
}

// result is what the report shows.
func (s *Server) result(in incident) progress.Entry {
	e := progress.Entry{SolvedAt: s.now().UTC(), Seconds: s.seconds(in), Hints: in.hints, SawSolution: in.sawSolution,
		Events: append([]progress.Event{}, in.events...), Missed: []progress.Step{}}
	for i, step := range in.challenge.Trail {
		if second, ok := in.seen[i]; ok {
			e.Events = append(e.Events, progress.Event{Second: min(second, e.Seconds), Kind: "step", Text: step.Text})
		} else {
			e.Missed = append(e.Missed, progress.Step{Text: step.Text, Command: step.Command})
		}
	}
	slices.SortStableFunc(e.Events, func(a, b progress.Event) int { return a.Second - b.Second })
	return e
}

var errNotActive = errors.New("this incident is not running, start it first")

type summary struct {
	ID         string          `json:"id"`
	Title      string          `json:"title"`
	Page       string          `json:"page"`
	Topic      string          `json:"topic"`
	Difficulty string          `json:"difficulty"`
	Minutes    int             `json:"minutes"`
	Result     *progress.Entry `json:"result"`
}

func summarise(c *challenge.Challenge, results map[string]progress.Entry) summary {
	out := summary{c.ID, c.Title, c.Page, c.Topic, c.Difficulty, c.Minutes, nil}
	if e, ok := results[c.ID]; ok {
		out.Result = &e
	}
	return out
}

func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	results := s.progress.All()
	list := make([]summary, 0, len(s.challenges))
	for _, c := range s.challenges {
		list = append(list, summarise(c, results))
	}
	active := ""
	if in, ok := s.current(nil); ok {
		active = in.challenge.ID
	}
	reply(w, map[string]any{"challenges": list, "active": active})
}

func (s *Server) detail(w http.ResponseWriter, r *http.Request, c *challenge.Challenge) {
	in, running := s.current(c)
	hints := []string{}
	for i := range in.hints {
		html, err := c.HintHTML(i)
		if err != nil {
			fail(w, http.StatusInternalServerError, err)
			return
		}
		hints = append(hints, html)
	}
	elapsed := 0
	if running {
		elapsed = s.seconds(in)
	}
	reply(w, map[string]any{
		"challenge": summarise(c, s.progress.All()),
		"task":      c.Task,
		"hints":     hints,
		"hintCount": len(c.Hints),
		"running":   running,
		"solved":    in.solved,
		"elapsed":   elapsed,
		"ready":     running || s.sandbox.Ready(r.Context(), c.Topic),
	})
}

// prepare downloads what the incident needs, which can take minutes. It is separate from start, so that
// the incident that is open now keeps working meanwhile, and survives when the download fails.
func (s *Server) prepare(w http.ResponseWriter, r *http.Request, c *challenge.Challenge) {
	// A closed tab does not stop a download that is halfway.
	if err := s.sandbox.Prepare(context.WithoutCancel(r.Context()), c.Topic); err != nil {
		fail(w, http.StatusBadGateway, err)
		return
	}
	reply(w, map[string]any{})
}

// start begins an incident, or resets it if it is already running.
func (s *Server) start(w http.ResponseWriter, r *http.Request, c *challenge.Challenge) {
	s.work.Lock()
	defer s.work.Unlock()
	next := &incident{challenge: c, startedAt: s.now()}
	// A closed tab must not leave a half-built container, so the browser cannot cancel this.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 2*time.Minute)
	defer cancel()
	old := s.setActive(nil)
	if old != nil {
		if old.challenge == c && !old.solved {
			next.startedAt, next.hints, next.sawSolution = old.startedAt, old.hints, old.sawSolution
			next.events, next.seen = old.events, s.look(ctx, *old)
			s.record(next, "reset", "")
		}
		if err := s.sandbox.Remove(old.container); err != nil {
			log.Printf("could not remove the previous container: %v", err)
		}
	}
	id, err := s.sandbox.Start(ctx, c)
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	next.container = id
	s.setActive(next)
	reply(w, map[string]any{})
}

func (s *Server) check(w http.ResponseWriter, r *http.Request, c *challenge.Challenge) {
	s.work.Lock()
	defer s.work.Unlock()
	in, ok := s.current(c)
	if !ok {
		fail(w, http.StatusConflict, errNotActive)
		return
	}
	res, err := s.sandbox.Run(r.Context(), in.container, c.Check, sandbox.CheckLimit)
	if errors.Is(err, sandbox.ErrDisk) {
		fail(w, http.StatusConflict, err)
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, errors.Join(errors.New("the check could not run, try resetting the incident"), err))
		return
	}
	if res.ExitCode != 0 {
		message := res.Output
		if message == "" {
			message = "It is still broken"
		}
		if !in.solved {
			s.change(c, func(in *incident) { s.record(in, "check", message) })
		}
		reply(w, map[string]any{"solved": false, "message": message})
		return
	}
	if !in.solved {
		in.seen = s.look(r.Context(), in)
		if err := s.progress.Solve(c.ID, s.result(in)); err != nil {
			fail(w, http.StatusInternalServerError, err)
			return
		}
		s.change(c, func(in *incident) { in.solved = true })
	}
	reply(w, map[string]any{"solved": true, "result": s.progress.All()[c.ID]})
}

func (s *Server) hint(w http.ResponseWriter, r *http.Request, c *challenge.Challenge) {
	if !s.change(c, func(in *incident) {
		if in.hints < len(c.Hints) {
			in.hints++
			if !in.solved {
				s.record(in, "hint", strconv.Itoa(in.hints))
			}
		}
	}) {
		fail(w, http.StatusConflict, errNotActive)
		return
	}
	s.detail(w, r, c)
}

func (s *Server) solution(w http.ResponseWriter, r *http.Request, c *challenge.Challenge) {
	s.change(c, func(in *incident) {
		if !in.sawSolution && !in.solved {
			s.record(in, "solution", "")
		}
		in.sawSolution = true
	})
	reply(w, map[string]any{"solution": c.Solution})
}

func (s *Server) note(w http.ResponseWriter, r *http.Request, c *challenge.Challenge) {
	var body struct{ Note string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		fail(w, http.StatusBadRequest, errors.New("the note is too long or not valid"))
		return
	}
	if err := s.progress.SetNote(c.ID, strings.TrimSpace(body.Note)); err != nil {
		fail(w, http.StatusConflict, err)
		return
	}
	reply(w, map[string]any{})
}

func (s *Server) stop(w http.ResponseWriter, r *http.Request) {
	s.Close()
	reply(w, map[string]any{})
}

func (s *Server) withChallenge(h func(http.ResponseWriter, *http.Request, *challenge.Challenge)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		for _, c := range s.challenges {
			if c.ID == r.PathValue("id") {
				h(w, r, c)
				return
			}
		}
		fail(w, http.StatusNotFound, errors.New("there is no such challenge"))
	}
}

func reply(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("reply: %v", err)
	}
}

func fail(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}
