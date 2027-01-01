package server

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

const policy = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"connect-src 'self'; img-src 'self' data:; font-src 'self'; " +
	"base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// protect refuses requests that other websites can cause. A browser lets any page send requests to
// 127.0.0.1, and a page can point its own domain there (DNS rebinding), which the Host header shows.
func protect(port int, next http.Handler) http.Handler {
	hosts := []string{fmt.Sprintf("127.0.0.1:%d", port), fmt.Sprintf("localhost:%d", port)}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", policy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		origin := r.Header.Get("Origin")
		if !slices.Contains(hosts, r.Host) || (origin != "" && origin != "http://"+r.Host) {
			fail(w, http.StatusForbidden, errors.New("this address is not allowed"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// requireToken accepts the token as a bearer token, or as a WebSocket subprotocol because browsers
// cannot set headers on a WebSocket.
func requireToken(token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		given, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if _, second, ok := strings.Cut(r.Header.Get("Sec-WebSocket-Protocol"), ","); given == "" && ok {
			given = strings.TrimSpace(second)
		}
		if subtle.ConstantTimeCompare([]byte(given), []byte(token)) != 1 {
			fail(w, http.StatusUnauthorized, errors.New("open the link that start.sh printed when it started"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
