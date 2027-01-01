package server

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestOnlyOurOwnPageIsServed(t *testing.T) {
	static := fstest.MapFS{"index.html": {Data: []byte("<h1>page</h1>")}}
	h := New(nil, nil, nil).Handler(static, "secret", 9110)
	tests := []struct {
		name, method, path, host string
		header                   map[string]string
		want                     int
	}{
		{"page needs no token", "GET", "/", "127.0.0.1:9110", nil, 200},
		{"localhost works too", "GET", "/", "localhost:9110", nil, 200},
		{"rebound domain", "GET", "/", "evil.example:9110", nil, 403},
		{"other port", "GET", "/", "127.0.0.1:80", nil, 403},
		{"API without token", "POST", "/api/stop", "127.0.0.1:9110", nil, 401},
		{"API with wrong token", "POST", "/api/stop", "127.0.0.1:9110", map[string]string{"Authorization": "Bearer nope"}, 401},
		{"terminal without token", "GET", "/api/terminal", "127.0.0.1:9110", map[string]string{"Sec-WebSocket-Protocol": "mockoutages"}, 401},
		{"foreign page with token", "GET", "/api/terminal", "127.0.0.1:9110", map[string]string{"Authorization": "Bearer secret", "Origin": "http://evil.example"}, 403},
		{"page on another local port", "POST", "/api/stop", "127.0.0.1:9110", map[string]string{"Authorization": "Bearer secret", "Origin": "http://127.0.0.1:3000"}, 403},
		{"own page with token", "GET", "/api/terminal", "127.0.0.1:9110", map[string]string{"Authorization": "Bearer secret", "Origin": "http://127.0.0.1:9110"}, 409},
		{"own socket with token", "GET", "/api/terminal", "127.0.0.1:9110", map[string]string{"Sec-WebSocket-Protocol": "mockoutages, secret"}, 409},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, tt.path, nil)
			r.Host = tt.host
			for k, v := range tt.header {
				r.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tt.want {
				t.Errorf("got status %d, want %d: %s", w.Code, tt.want, w.Body)
			}
			if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self';") {
				t.Errorf("content security policy is %q", csp)
			}
		})
	}
}
