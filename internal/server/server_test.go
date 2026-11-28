package server

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestRouter(t *testing.T) (*Web, http.Handler) {
	t.Helper()
	wb := &Web{ListenAddr: "127.0.0.1:0", Version: "test"}
	router, err := wb.router()
	require.NoError(t, err)
	return wb, router
}

func serve(router http.Handler, method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(method, target, http.NoBody))
	return rec
}

func TestPing(t *testing.T) {
	// arrange
	_, router := newTestRouter(t)

	// act
	rec := serve(router, http.MethodGet, "/ping")

	// assert
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "pong", rec.Body.String())
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
}

func TestSecurityHeadersOnEveryAnswer(t *testing.T) {
	// arrange
	_, router := newTestRouter(t)

	for _, target := range []string{"/ping", "/", "/vocabulary", "/api/nothing", "/static/bad/app/manifest.json"} {
		t.Run(target, func(t *testing.T) {
			// act
			rec := serve(router, http.MethodGet, target)

			// assert
			h := rec.Header()
			assert.Equal(t, contentSecurityPolicy, h.Get("Content-Security-Policy"))
			assert.Equal(t, "nosniff", h.Get("X-Content-Type-Options"))
			assert.Equal(t, "same-origin", h.Get("Referrer-Policy"))
			assert.Equal(t, "same-origin", h.Get("Cross-Origin-Resource-Policy"))
			assert.Equal(t, "DENY", h.Get("X-Frame-Options"))
		})
	}
}

func TestShellLinksTheBundle(t *testing.T) {
	// arrange
	wb, router := newTestRouter(t)

	// act
	rec := serve(router, http.MethodGet, "/learn")

	// assert
	assert.Equal(t, http.StatusOK, rec.Code)
	body := rec.Body.String()
	assert.Contains(t, body, `<script type="module" src="/static/`+wb.shell.version+`/app/assets/index.js">`)
	assert.Contains(t, body, `id="recall-root"`)
	assert.NotContains(t, body, "<script>")
}

func TestStatic(t *testing.T) {
	// arrange
	wb, router := newTestRouter(t)
	base := "/static/" + wb.shell.version + "/app/"

	tests := []struct {
		name   string
		target string
		status int
	}{
		{name: "the entry", target: base + "assets/index.js", status: http.StatusOK},
		{name: "another build", target: "/static/0000/app/assets/index.js", status: http.StatusNotFound},
		{name: "missing file", target: base + "assets/missing.js", status: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// act
			rec := serve(router, http.MethodGet, tt.target)

			// assert
			assert.Equal(t, tt.status, rec.Code)
		})
	}
}

func TestUnknownAPIPathIsNotTheShell(t *testing.T) {
	// arrange
	_, router := newTestRouter(t)

	// act
	rec := serve(router, http.MethodGet, "/api/unknown")

	// assert
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.NotContains(t, rec.Body.String(), "recall-root")
}

func TestRunStopsWhenContextIsCanceled(t *testing.T) {
	// arrange
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	wb := &Web{ListenAddr: addr, Version: "test"}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	// act
	go func() { done <- wb.Run(ctx) }()
	require.Eventually(t, func() bool {
		resp, getErr := http.Get("http://" + addr + "/ping")
		if getErr != nil {
			return false
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return strings.TrimSpace(string(body)) == "pong"
	}, 5*time.Second, 20*time.Millisecond)
	cancel()

	// assert
	select {
	case runErr := <-done:
		assert.NoError(t, runErr)
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after the context was canceled")
	}
}

func TestRunRefusesEmptyAddress(t *testing.T) {
	// act
	err := (&Web{}).Run(context.Background())

	// assert
	require.Error(t, err)
}
