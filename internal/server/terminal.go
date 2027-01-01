package server

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/coder/websocket"

	"github.com/akassharjun/mockoutages/internal/sandbox"
)

// terminal connects a browser terminal to a new shell in the active container. Binary messages are
// keystrokes and output. A text message from the browser is a new size: {"cols": 80, "rows": 24}.
func (s *Server) terminal(w http.ResponseWriter, r *http.Request) {
	in, ok := s.current(nil)
	if !ok {
		fail(w, http.StatusConflict, errNotActive)
		return
	}
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"mockoutages"}})
	if err != nil {
		return // Accept has replied
	}
	defer ws.CloseNow()
	ws.SetReadLimit(1 << 20)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	q := r.URL.Query()
	shell, err := s.sandbox.Shell(ctx, in.container, size(q.Get("cols"), 80), size(q.Get("rows"), 24))
	if err != nil {
		log.Printf("terminal: %v", err)
		ws.Close(websocket.StatusInternalError, "the shell did not start")
		return
	}
	defer shell.Close()

	go func() {
		defer cancel()
		buf := make([]byte, 32<<10)
		for {
			n, err := shell.Read(buf)
			if n > 0 && ws.Write(ctx, websocket.MessageBinary, buf[:n]) != nil {
				return
			}
			if err != nil {
				ws.Close(websocket.StatusNormalClosure, "the shell ended")
				return
			}
		}
	}()
	receive(ctx, ws, shell)
}

func receive(ctx context.Context, ws *websocket.Conn, shell *sandbox.Shell) {
	for {
		kind, data, err := ws.Read(ctx)
		if err != nil {
			return
		}
		if kind == websocket.MessageBinary {
			if _, err := shell.Write(data); err != nil {
				return
			}
			continue
		}
		var to struct{ Cols, Rows uint }
		if json.Unmarshal(data, &to) != nil || to.Cols == 0 || to.Rows == 0 || to.Cols > 1000 || to.Rows > 1000 {
			continue
		}
		if err := shell.Resize(ctx, to.Cols, to.Rows); err != nil {
			return
		}
	}
}

func size(s string, fallback uint) uint {
	n, err := strconv.ParseUint(s, 10, 32)
	if err != nil || n == 0 || n > 1000 {
		return fallback
	}
	return uint(n)
}
