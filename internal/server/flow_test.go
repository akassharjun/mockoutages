//go:build docker

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"

	"github.com/akassharjun/mockoutages/internal/challenge"
	"github.com/akassharjun/mockoutages/internal/progress"
	"github.com/akassharjun/mockoutages/internal/sandbox"
)

type site struct {
	t    *testing.T
	s    *Server
	sb   *sandbox.Sandbox
	http *httptest.Server
}

func open(t *testing.T, role string) site {
	t.Helper()
	var all []*challenge.Challenge
	for _, id := range []string{"port-thief", "wrong-address"} {
		c, err := challenge.Load(filepath.Join("../../challenges", id))
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, c)
	}
	sb, err := sandbox.New(t.Context(), role)
	if err != nil {
		t.Fatal(err)
	}
	store, err := progress.Open(filepath.Join(t.TempDir(), "progress.json"))
	if err != nil {
		t.Fatal(err)
	}
	s := New(all, sb, store)
	srv := httptest.NewUnstartedServer(nil)
	u, _ := url.Parse("http://" + srv.Listener.Addr().String())
	port, _ := strconv.Atoi(u.Port())
	srv.Config.Handler = s.Handler(fstest.MapFS{}, "secret", port)
	srv.Start()
	t.Cleanup(func() {
		srv.Close()
		s.Close()
		if err := sb.Clean(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return site{t, s, sb, srv}
}

func (x site) call(method, path, body string, status int) map[string]any {
	x.t.Helper()
	req, err := http.NewRequest(method, x.http.URL+"/api/"+path, bytes.NewBufferString(body))
	if err != nil {
		x.t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer secret")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		x.t.Fatal(err)
	}
	defer res.Body.Close()
	out := map[string]any{}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		x.t.Fatal(err)
	}
	if res.StatusCode != status {
		x.t.Fatalf("%s %s: status %d, want %d: %v", method, path, res.StatusCode, status, out)
	}
	return out
}

// What bash writes to its history when somebody lists the ports now.
const typed = `printf '#%s\nss -ltnp\n' "$(date +%s)" >> /root/.bash_history`

func must(in incident, ok bool) incident {
	if !ok {
		panic("no active incident")
	}
	return in
}

func TestSolvingAnIncident(t *testing.T) {
	t.Parallel()
	x := open(t, "flow-test")
	c := x.s.challenges[0]
	x.call("POST", "challenges/port-thief/check", "", 409)
	x.call("POST", "challenges/port-thief/start", "", 200)
	if got := x.call("POST", "challenges/port-thief/check", "", 200); got["solved"] != false || !strings.Contains(got["message"].(string), "orders ok") {
		t.Errorf("check before the fix: %v", got)
	}
	x.call("PUT", "challenges/port-thief/note", `{"note":"early"}`, 409)
	if got := x.call("POST", "challenges/port-thief/hint", "", 200); len(got["hints"].([]any)) != 1 {
		t.Errorf("after one hint: %v", got["hints"])
	}

	if _, err := x.sb.Run(t.Context(), must(x.s.current(c)).container, typed, sandbox.SetupLimit); err != nil {
		t.Fatal(err)
	}
	before, _ := x.s.current(c)
	x.call("POST", "challenges/port-thief/start", "", 200)
	after, _ := x.s.current(c)
	if after.container == before.container || after.hints != 1 || !after.startedAt.Equal(before.startedAt) {
		t.Errorf("a reset must replace the container and keep the clock and hints: %+v, %+v", before, after)
	}

	x.s.now = func() time.Time { return after.startedAt.Add(12 * time.Minute) }
	if _, err := x.sb.Run(t.Context(), after.container, c.Solve, sandbox.SetupLimit); err != nil {
		t.Fatal(err)
	}
	if got := x.call("POST", "challenges/port-thief/check", "", 200); got["solved"] != true {
		t.Fatalf("check after the fix: %v", got)
	}
	x.call("PUT", "challenges/port-thief/note", `{"note":"port was taken"}`, 200)
	e := x.s.progress.All()["port-thief"]
	if e.Seconds != 720 || e.Hints != 1 || e.Note != "port was taken" {
		t.Errorf("saved progress: %+v", e)
	}
	var kinds []string
	for _, ev := range e.Events {
		kinds = append(kinds, ev.Kind)
	}
	slices.Sort(kinds)
	// The command was typed before the reset, which throws the machine away but not what it showed.
	if !slices.Equal(kinds, []string{"check", "hint", "reset", "step"}) {
		t.Errorf("events: %+v", e.Events)
	}
	if len(e.Missed) != len(c.Trail)-1 || e.Missed[0].Command == "" {
		t.Errorf("missed: %+v", e.Missed)
	}
}

func TestStartingTwoAtOnceLeavesOne(t *testing.T) {
	t.Parallel()
	x := open(t, "race-test")
	var wg sync.WaitGroup
	for _, id := range []string{"port-thief", "wrong-address"} {
		wg.Go(func() { x.call("POST", "challenges/"+id+"/start", "", 200) })
	}
	wg.Wait()
	if n, err := x.sb.Count(t.Context()); err != nil || n != 1 {
		t.Errorf("%d containers, want 1 (%v)", n, err)
	}
	// What a crash leaves behind, the next start cleans up.
	if err := x.sb.Clean(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n, _ := x.sb.Count(t.Context()); n != 0 {
		t.Errorf("%d containers after cleaning", n)
	}
}

func TestTerminal(t *testing.T) {
	t.Parallel()
	x := open(t, "terminal-test")
	x.call("POST", "challenges/port-thief/start", "", 200)
	ws, _, err := websocket.Dial(t.Context(), x.http.URL+"/api/terminal?cols=91&rows=33", &websocket.DialOptions{
		Subprotocols: []string{"mockoutages", "secret"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	expect := func(send, want string) {
		t.Helper()
		if err := ws.Write(t.Context(), websocket.MessageBinary, []byte(send)); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		for seen := ""; !strings.Contains(seen, want); {
			_, data, err := ws.Read(ctx)
			if err != nil {
				t.Fatalf("waiting for %q: %v after %q", want, err, seen)
			}
			seen += string(data)
		}
	}
	expect("stty size\n", "33 91")
	if err := ws.Write(t.Context(), websocket.MessageText, []byte(`{"cols":100,"rows":40}`)); err != nil {
		t.Fatal(err)
	}
	expect("sleep 0.3; stty size\n", "40 100")
}
