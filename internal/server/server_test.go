package server

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aleksey925/recall/internal/auth"
	"github.com/aleksey925/recall/internal/db"
	"github.com/aleksey925/recall/internal/store"
)

const (
	alice = "alice"
	bob   = "bob"
	host  = "http://recall.test"
)

type testServer struct {
	t      *testing.T
	web    *Web
	router http.Handler
	store  *store.Store
}

type session struct {
	cookie *http.Cookie
	csrf   string
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	dir := t.TempDir()
	d, err := db.Open(context.Background(), filepath.Join(dir, "recall.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = d.Close(context.Background()) })
	authSvc, err := auth.NewService(auth.Config{
		Users: []string{"alice:alice-pw", "bob:bob-pw"}, SecretFile: filepath.Join(dir, "session.key"),
		TTL: time.Hour, Secure: auth.SecureAuto,
	})
	require.NoError(t, err)
	st := store.New(d)
	wb := &Web{ListenAddr: "127.0.0.1:0", Version: "test", Auth: authSvc, Store: st}
	router, err := wb.router()
	require.NoError(t, err)
	return &testServer{t: t, web: wb, router: router, store: st}
}

func (ts *testServer) do(method, target string, body io.Reader, prepare ...func(*http.Request)) *httptest.ResponseRecorder {
	ts.t.Helper()
	if body == nil {
		body = http.NoBody
	}
	r := httptest.NewRequest(method, host+target, body)
	for _, fn := range prepare {
		fn(r)
	}
	rec := httptest.NewRecorder()
	ts.router.ServeHTTP(rec, r)
	return rec
}

func form(values url.Values) func(*http.Request) {
	return func(r *http.Request) {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Body = io.NopCloser(strings.NewReader(values.Encode()))
	}
}

func (ts *testServer) login(user string) session {
	ts.t.Helper()
	rec := ts.do(http.MethodPost, "/login", nil, form(url.Values{"username": {user}, "password": {user + "-pw"}}))
	require.Equal(ts.t, http.StatusSeeOther, rec.Code, rec.Body.String())
	cookies := rec.Result().Cookies()
	require.Len(ts.t, cookies, 1)
	s := session{cookie: cookies[0]}
	me := ts.do(http.MethodGet, "/api/me", nil, s.apply)
	require.Equal(ts.t, http.StatusOK, me.Code)
	var res meResponse
	require.NoError(ts.t, json.Unmarshal(me.Body.Bytes(), &res))
	s.csrf = res.CSRF
	return s
}

func (s session) apply(r *http.Request) {
	r.AddCookie(s.cookie)
}

func (s session) write(r *http.Request) {
	r.AddCookie(s.cookie)
	r.Header.Set(auth.CSRFHeader, s.csrf)
	r.Header.Set("Origin", host)
	r.Header.Set("Content-Type", "application/json")
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &v), rec.Body.String())
	return v
}

type errorBody struct {
	Error struct {
		Code  string `json:"code"`
		Field string `json:"field"`
	} `json:"error"`
}

func TestPingWithoutSession(t *testing.T) {
	// arrange
	ts := newTestServer(t)

	// act
	rec := ts.do(http.MethodGet, "/ping", nil)

	// assert
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "pong", rec.Body.String())
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
}

func TestSecurityHeadersOnEveryAnswer(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	requests := []struct {
		method, target string
		prepare        func(*http.Request)
	}{
		{http.MethodGet, "/ping", nil},
		{http.MethodGet, "/login", nil},
		{http.MethodGet, "/vocabulary", nil},
		{http.MethodGet, "/vocabulary", s.apply},
		{http.MethodGet, "/api/me", nil},
		{http.MethodGet, "/api/me", s.apply},
		{http.MethodGet, "/api/nothing", s.apply},
		{http.MethodGet, "/static/bad/app/manifest.json", nil},
		{http.MethodPatch, "/api/settings", s.apply},
	}
	for _, req := range requests {
		t.Run(req.method+" "+req.target, func(t *testing.T) {
			var prepare []func(*http.Request)
			if req.prepare != nil {
				prepare = append(prepare, req.prepare)
			}

			// act
			rec := ts.do(req.method, req.target, nil, prepare...)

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

func TestPagesNeedASession(t *testing.T) {
	// arrange
	ts := newTestServer(t)

	// act
	rec := ts.do(http.MethodGet, "/vocabulary", nil)

	// assert
	assert.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, "/login?from=%2Fvocabulary", rec.Header().Get("Location"))
}

func TestShellLinksTheBundle(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)

	// act
	rec := ts.do(http.MethodGet, "/learn", nil, s.apply)

	// assert
	assert.Equal(t, http.StatusOK, rec.Code)
	body := rec.Body.String()
	assert.Contains(t, body, `<script type="module" src="/static/`+ts.web.shell.version+`/app/assets/index.js">`)
	assert.NotContains(t, body, "<script>")
}

func TestStatic(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	base := "/static/" + ts.web.shell.version + "/"
	tests := []struct {
		name   string
		target string
		status int
		cache  string
	}{
		{name: "the entry", target: base + "app/assets/index.js", status: http.StatusOK, cache: immutableCache},
		{name: "the themes", target: base + "app/themes.css", status: http.StatusOK, cache: immutableCache},
		{name: "the sign-in stylesheet", target: base + "login/login.css", status: http.StatusOK, cache: immutableCache},
		{name: "another build", target: "/static/0000/app/assets/index.js", status: http.StatusNotFound},
		{name: "missing file", target: base + "app/assets/missing.js", status: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// act
			rec := ts.do(http.MethodGet, tt.target, nil)

			// assert
			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.cache, rec.Header().Get("Cache-Control"))
		})
	}
}

func TestLoginPage(t *testing.T) {
	// arrange
	ts := newTestServer(t)

	// act
	rec := ts.do(http.MethodGet, "/login?from=/vocabulary", nil)

	// assert
	assert.Equal(t, http.StatusOK, rec.Code)
	body := rec.Body.String()
	assert.Contains(t, body, `name="from" value="/vocabulary"`)
	assert.Contains(t, body, "Sign in to continue learning")
}

func TestLoginRedirectsBackAndCreatesSettings(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	values := url.Values{"username": {alice}, "password": {"alice-pw"}, "from": {"/vocabulary"}}

	// act
	rec := ts.do(http.MethodPost, "/login", nil, form(values))

	// assert
	assert.Equal(t, http.StatusSeeOther, rec.Code)
	assert.Equal(t, "/vocabulary", rec.Header().Get("Location"))
	var n int
	require.NoError(t, ts.store.DB().R.QueryRowContext(context.Background(),
		"SELECT COUNT(*) FROM user_settings WHERE user_name = ?", alice).Scan(&n))
	assert.Equal(t, 1, n)
}

func TestLoginWithAWrongPassword(t *testing.T) {
	// arrange
	ts := newTestServer(t)

	// act
	rec := ts.do(http.MethodPost, "/login", nil, form(url.Values{"username": {alice}, "password": {"nope"}}))

	// assert
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Contains(t, rec.Body.String(), "Wrong username or password")
	assert.Empty(t, rec.Result().Cookies())
}

func TestLoginIsRateLimited(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	var rec *httptest.ResponseRecorder

	// act
	for range 6 {
		rec = ts.do(http.MethodPost, "/login", nil, form(url.Values{"username": {alice}, "password": {"nope"}}))
	}

	// assert
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Contains(t, rec.Body.String(), "Too many attempts, try again in 1 min")
	assert.NotEmpty(t, rec.Header().Get("Retry-After"))
}

func TestLoginFromAForeignOrigin(t *testing.T) {
	// arrange
	ts := newTestServer(t)

	// act
	rec := ts.do(http.MethodPost, "/login", nil, form(url.Values{"username": {alice}, "password": {"alice-pw"}}),
		func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") })

	// assert
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Empty(t, rec.Result().Cookies())
}

func TestMe(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)

	// act
	rec := ts.do(http.MethodGet, "/api/me", nil, s.apply)

	// assert
	assert.Equal(t, meResponse{User: alice, CSRF: s.csrf, Version: "test", Settings: decode[meResponse](t, rec).Settings},
		decode[meResponse](t, rec))
	assert.NotEmpty(t, s.csrf)
	assert.Equal(t, store.DefaultSettings.DailyGoal, decode[meResponse](t, rec).Settings.DailyGoal)
}

func TestAPIWithoutSession(t *testing.T) {
	// arrange
	ts := newTestServer(t)

	// act
	rec := ts.do(http.MethodGet, "/api/offline/snapshot", nil)

	// assert
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, "unauthorized", decode[errorBody](t, rec).Error.Code)
}

func TestSnapshotIsolation(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	a := ts.login(alice)
	b := ts.login(bob)
	require.NoError(t, ts.store.Tx(context.Background(), func(tx *store.Tx) error {
		_, err := tx.CreateCategory(alice, "Private", "el", "")
		return err
	}))

	// act
	aliceSnap := decode[map[string]any](t, ts.do(http.MethodGet, "/api/offline/snapshot", nil, a.apply))
	bobSnap := decode[map[string]any](t, ts.do(http.MethodGet, "/api/offline/snapshot?since=0", nil, b.apply))

	// assert
	assert.Len(t, aliceSnap["categories"], 1)
	assert.Equal(t, true, aliceSnap["full"])
	assert.Equal(t, []any{map[string]any{"id": float64(1), "deleted": true}}, bobSnap["categories"])
	bobFull := decode[map[string]any](t, ts.do(http.MethodGet, "/api/offline/snapshot", nil, b.apply))
	assert.Empty(t, bobFull["categories"])
	assert.Equal(t, false, bobSnap["full"])
}

func TestSnapshotRefusesABadSince(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)

	// act
	rec := ts.do(http.MethodGet, "/api/offline/snapshot?since=x", nil, s.apply)

	// assert
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "since", decode[errorBody](t, rec).Error.Field)
}

func TestSettings(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)

	// act
	rec := ts.do(http.MethodPatch, "/api/settings", strings.NewReader(`{"daily_goal":20}`), s.write)

	// assert
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	res := decode[struct {
		Changes struct {
			Settings store.Settings `json:"settings"`
		} `json:"changes"`
	}](t, rec)
	assert.Equal(t, 20, res.Changes.Settings.DailyGoal)
	other := decode[meResponse](t, ts.do(http.MethodGet, "/api/me", nil, ts.login(bob).apply))
	assert.Equal(t, store.DefaultSettings.DailyGoal, other.Settings.DailyGoal)
}

func TestWriteGuards(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	tests := []struct {
		name    string
		prepare func(*http.Request)
		body    string
		status  int
		code    string
	}{
		{name: "no csrf token", prepare: func(r *http.Request) { s.write(r); r.Header.Del(auth.CSRFHeader) },
			body: `{}`, status: http.StatusForbidden, code: "csrf"},
		{name: "foreign origin", prepare: func(r *http.Request) { s.write(r); r.Header.Set("Origin", "https://evil.example") },
			body: `{}`, status: http.StatusForbidden, code: "csrf"},
		{name: "no session", prepare: func(r *http.Request) { r.Header.Set(auth.CSRFHeader, s.csrf) },
			body: `{}`, status: http.StatusUnauthorized, code: "unauthorized"},
		{name: "invalid value", prepare: s.write, body: `{"daily_goal":99}`, status: http.StatusBadRequest, code: "validation"},
		{name: "unknown field", prepare: s.write, body: `{"theme":"dark"}`, status: http.StatusBadRequest, code: "validation"},
		{name: "too large", prepare: s.write, body: `{"native_lang":"` + strings.Repeat("a", maxJSONBody) + `"}`,
			status: http.StatusRequestEntityTooLarge, code: "too_large"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// act
			rec := ts.do(http.MethodPatch, "/api/settings", strings.NewReader(tt.body), tt.prepare)

			// assert
			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.code, decode[errorBody](t, rec).Error.Code)
		})
	}
}

func TestLogout(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)

	// act
	rec := ts.do(http.MethodPost, "/logout", nil, s.write)

	// assert
	assert.Equal(t, http.StatusNoContent, rec.Code)
	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	assert.Equal(t, -1, cookies[0].MaxAge)
}

func TestUnknownAPIPath(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)

	// act
	rec := ts.do(http.MethodGet, "/api/unknown", nil, s.apply)

	// assert
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Equal(t, "not_found", decode[errorBody](t, rec).Error.Code)
}

func TestRunStopsWhenContextIsCanceled(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	wb := &Web{ListenAddr: addr, Version: "test", Auth: ts.web.Auth, Store: ts.store}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	// act
	go func() { done <- wb.Run(ctx) }()
	require.Eventually(t, func() bool {
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/ping", http.NoBody)
		if reqErr != nil {
			return false
		}
		resp, getErr := http.DefaultClient.Do(req)
		if getErr != nil {
			return false
		}
		defer resp.Body.Close()
		return resp.StatusCode == http.StatusOK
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

func TestServiceWorkerCarriesItsConfig(t *testing.T) {
	// arrange
	ts := newTestServer(t)

	// act
	rec := ts.do(http.MethodGet, "/sw.js", nil)

	// assert
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "no-cache", rec.Header().Get("Cache-Control"))
	body := rec.Body.String()
	prefix, rest, found := strings.Cut(body, ";\n")
	require.True(t, found)
	var cfg workerConfig
	require.NoError(t, json.Unmarshal([]byte(strings.TrimPrefix(prefix, "self.recallOffline = ")), &cfg))
	static := "/static/" + ts.web.shell.version
	assert.Equal(t, static+"/shell.html", cfg.Shell)
	assert.Contains(t, cfg.Assets, static+"/app/assets/index.js")
	assert.Contains(t, cfg.Assets, static+"/boot/theme.js")
	assert.Contains(t, cfg.Assets, cfg.Shell)
	assert.NotContains(t, cfg.Assets, static+"/app/manifest.json")
	assert.NotEmpty(t, cfg.Build)
	assert.NotEmpty(t, rest)
}

func TestEveryWorkerAssetIsServed(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	body := ts.do(http.MethodGet, "/sw.js", nil).Body.String()
	prefix, _, _ := strings.Cut(body, ";\n")
	var cfg workerConfig
	require.NoError(t, json.Unmarshal([]byte(strings.TrimPrefix(prefix, "self.recallOffline = ")), &cfg))

	for _, asset := range cfg.Assets {
		// act
		rec := ts.do(http.MethodGet, asset, nil)

		// assert
		assert.Equal(t, http.StatusOK, rec.Code, asset)
	}
}

func TestOfflineShellIsTheAppShell(t *testing.T) {
	// arrange
	ts := newTestServer(t)

	// act
	rec := ts.do(http.MethodGet, "/static/"+ts.web.shell.version+"/shell.html", nil)
	stale := ts.do(http.MethodGet, "/static/0000/shell.html", nil)

	// assert
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, string(ts.web.shell.page), rec.Body.String())
	assert.Equal(t, http.StatusNotFound, stale.Code)
}

func TestManifest(t *testing.T) {
	// arrange
	ts := newTestServer(t)

	// act
	rec := ts.do(http.MethodGet, "/manifest.webmanifest", nil)

	// assert
	require.Equal(t, http.StatusOK, rec.Code)
	m := decode[webManifest](t, rec)
	assert.Equal(t, "Recall", m.Name)
	assert.Equal(t, "Recall", m.ShortName)
	assert.Equal(t, "standalone", m.Display)
	base := ts.web.staticBase() + "/icons/"
	assert.Equal(t, []manifestIcon{
		{Src: base + "favicon-48.png", Sizes: "48x48", Type: "image/png", Purpose: "any"},
		{Src: base + "icon-192.png", Sizes: "192x192", Type: "image/png", Purpose: "any"},
		{Src: base + "icon-512.png", Sizes: "512x512", Type: "image/png", Purpose: "any"},
		{Src: base + "icon-maskable-192.png", Sizes: "192x192", Type: "image/png", Purpose: "maskable"},
		{Src: base + "icon-maskable-512.png", Sizes: "512x512", Type: "image/png", Purpose: "maskable"},
	}, m.Icons)
}
