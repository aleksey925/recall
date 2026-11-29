package auth

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var start = time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)

type clock struct{ now time.Time }

func newTestService(t *testing.T, users ...string) (*Service, *clock) {
	t.Helper()
	if len(users) == 0 {
		users = []string{"alice:alice-pw", "bob:bob-pw"}
	}
	svc, err := NewService(Config{
		Users: users, SecretFile: filepath.Join(t.TempDir(), "session.key"), TTL: 720 * time.Hour, Secure: SecureAuto,
	})
	require.NoError(t, err)
	c := &clock{now: start}
	svc.SetClock(func() time.Time { return c.now })
	return svc, c
}

func login(t *testing.T, svc *Service, r *http.Request, user, password string) (*http.Cookie, error) {
	t.Helper()
	rec := httptest.NewRecorder()
	_, err := svc.Login(rec, r, user, password)
	if err != nil {
		return nil, err
	}
	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	return cookies[0], nil
}

func echoUser() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _ := User(r)
		_, _ = w.Write([]byte(user))
	})
}

func TestCookieNameDependsOnTLS(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(r *http.Request)
		want    string
		secure  bool
	}{
		{name: "plain http", prepare: func(*http.Request) {}, want: CookieName},
		{name: "tls", prepare: func(r *http.Request) { r.TLS = &tls.ConnectionState{} }, want: SecureCookieName, secure: true},
		{name: "behind a proxy", prepare: func(r *http.Request) { r.Header.Set("X-Forwarded-Proto", "https") },
			want: SecureCookieName, secure: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			svc, _ := newTestService(t)
			r := httptest.NewRequest(http.MethodPost, "/login", http.NoBody)
			tt.prepare(r)

			// act
			cookie, err := login(t, svc, r, "alice", "alice-pw")

			// assert
			require.NoError(t, err)
			assert.Equal(t, tt.want, cookie.Name)
			assert.Equal(t, tt.secure, cookie.Secure)
			assert.True(t, cookie.HttpOnly)
			assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
			assert.Equal(t, "/", cookie.Path)
		})
	}
}

func TestWrongPassword(t *testing.T) {
	// arrange
	svc, _ := newTestService(t)

	// act
	_, wrongPw := login(t, svc, httptest.NewRequest(http.MethodPost, "/login", http.NoBody), "alice", "nope")
	_, unknown := login(t, svc, httptest.NewRequest(http.MethodPost, "/login", http.NoBody), "carol", "alice-pw")

	// assert
	require.ErrorIs(t, wrongPw, ErrWrongPassword)
	require.ErrorIs(t, unknown, ErrWrongPassword)
}

func TestLoginIsRateLimitedByName(t *testing.T) {
	// arrange
	svc, _ := newTestService(t)
	var last error

	// act
	for i := range loginBurst + 1 {
		r := httptest.NewRequest(http.MethodPost, "/login", http.NoBody)
		r.RemoteAddr = "10.0.0." + string(rune('1'+i)) + ":1234"
		_, last = svc.Login(httptest.NewRecorder(), r, "alice", "nope")
	}
	wait, err := svc.Login(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/login", http.NoBody), "alice", "alice-pw")

	// assert
	require.ErrorIs(t, last, ErrRateLimited)
	require.ErrorIs(t, err, ErrRateLimited)
	assert.Positive(t, wait)
}

func TestMiddleware(t *testing.T) {
	// arrange
	svc, _ := newTestService(t)
	cookie, err := login(t, svc, httptest.NewRequest(http.MethodPost, "/login", http.NoBody), "alice", "alice-pw")
	require.NoError(t, err)
	handler := svc.Middleware(echoUser())
	tests := []struct {
		name     string
		path     string
		signedIn bool
		status   int
		body     string
		location string
	}{
		{name: "signed in", path: "/api/me", signedIn: true, status: http.StatusOK, body: "alice"},
		{name: "api without a session", path: "/api/me", status: http.StatusUnauthorized},
		{name: "page without a session", path: "/vocabulary?x=1", status: http.StatusFound, location: "/login?from=%2Fvocabulary%3Fx%3D1"},
		{name: "ping is public", path: "/ping", status: http.StatusOK},
		{name: "static is public", path: "/static/abc/app/x.js", status: http.StatusOK},
		{name: "login is public", path: "/login", status: http.StatusOK},
		{name: "a path that only starts like a public one", path: "/loginx", status: http.StatusFound,
			location: "/login?from=%2Floginx"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, tt.path, http.NoBody)
			if tt.signedIn {
				r.AddCookie(cookie)
			}
			rec := httptest.NewRecorder()

			// act
			handler.ServeHTTP(rec, r)

			// assert
			assert.Equal(t, tt.status, rec.Code)
			if tt.body != "" {
				assert.Equal(t, tt.body, rec.Body.String())
			}
			assert.Equal(t, tt.location, rec.Header().Get("Location"))
		})
	}
}

func TestSessionSlides(t *testing.T) {
	// arrange
	svc, c := newTestService(t)
	cookie, err := login(t, svc, httptest.NewRequest(http.MethodPost, "/login", http.NoBody), "alice", "alice-pw")
	require.NoError(t, err)
	handler := svc.Middleware(echoUser())
	request := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/api/me", http.NoBody)
		r.AddCookie(cookie)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, r)
		return rec
	}

	// act
	c.now = start.Add(100 * time.Hour)
	early := request()
	c.now = start.Add(500 * time.Hour)
	late := request()
	c.now = start.Add(721 * time.Hour)
	expired := request()

	// assert
	assert.Empty(t, early.Result().Cookies())
	require.Len(t, late.Result().Cookies(), 1)
	assert.Equal(t, http.StatusUnauthorized, expired.Code)
}

func TestSessionDoesNotSlideOnAPublicPath(t *testing.T) {
	// arrange
	svc, c := newTestService(t)
	cookie, err := login(t, svc, httptest.NewRequest(http.MethodPost, "/login", http.NoBody), "alice", "alice-pw")
	require.NoError(t, err)
	r := httptest.NewRequest(http.MethodGet, "/static/v1/app/index.js", http.NoBody)
	r.AddCookie(cookie)
	rec := httptest.NewRecorder()
	c.now = start.Add(500 * time.Hour)

	// act
	svc.Middleware(echoUser()).ServeHTTP(rec, r)

	// assert
	assert.Empty(t, rec.Result().Cookies())
	assert.Equal(t, "alice", rec.Body.String())
}

func TestRemovedUserLosesTheSession(t *testing.T) {
	// arrange
	dir := t.TempDir()
	cfg := Config{Users: []string{"alice:alice-pw"}, SecretFile: filepath.Join(dir, "key"), TTL: time.Hour, Secure: SecureAuto}
	first, err := NewService(cfg)
	require.NoError(t, err)
	cookie, err := login(t, first, httptest.NewRequest(http.MethodPost, "/login", http.NoBody), "alice", "alice-pw")
	require.NoError(t, err)
	cfg.Users = []string{"bob:bob-pw"}
	second, err := NewService(cfg)
	require.NoError(t, err)
	r := httptest.NewRequest(http.MethodGet, "/api/me", http.NoBody)
	r.AddCookie(cookie)
	rec := httptest.NewRecorder()

	// act
	second.Middleware(echoUser()).ServeHTTP(rec, r)

	// assert
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestSecretFileIsKeptPrivate(t *testing.T) {
	// arrange
	path := filepath.Join(t.TempDir(), "sub", "session.key")

	// act
	first := loadSecret(path)
	second := loadSecret(path)

	// assert
	assert.Equal(t, first, second)
	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestUsersFile(t *testing.T) {
	// arrange
	hash, err := HashPassword("carol-pw")
	require.NoError(t, err)
	file := filepath.Join(t.TempDir(), "users")
	require.NoError(t, os.WriteFile(file, []byte("# people\ncarol:"+hash+"\n\n"), 0o600))
	svc, err := NewService(Config{UsersFile: file, SecretFile: filepath.Join(t.TempDir(), "k"), TTL: time.Hour, Secure: SecureNever})
	require.NoError(t, err)

	// act
	_, loginErr := login(t, svc, httptest.NewRequest(http.MethodPost, "/login", http.NoBody), "carol", "carol-pw")

	// assert
	require.NoError(t, loginErr)
}

func TestNoUsersIsRefused(t *testing.T) {
	// act
	_, err := NewService(Config{SecretFile: filepath.Join(t.TempDir(), "k"), TTL: time.Hour, Secure: SecureAuto})

	// assert
	require.ErrorContains(t, err, "no users")
}

func TestCSRF(t *testing.T) {
	// arrange
	svc, _ := newTestService(t)
	cookie, err := login(t, svc, httptest.NewRequest(http.MethodPost, "/login", http.NoBody), "alice", "alice-pw")
	require.NoError(t, err)
	var token string
	svc.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { token = svc.CSRFToken(r) })).
		ServeHTTP(httptest.NewRecorder(), withCookie(httptest.NewRequest(http.MethodGet, "/api/me", http.NoBody), cookie))
	handler := svc.Middleware(svc.RequireCSRF(echoUser()))
	tests := []struct {
		name   string
		token  string
		origin string
		cookie bool
		status int
	}{
		{name: "token and same origin", token: token, origin: "http://example.com", cookie: true, status: http.StatusOK},
		{name: "no token", origin: "http://example.com", cookie: true, status: http.StatusForbidden},
		{name: "wrong token", token: "x" + token, cookie: true, status: http.StatusForbidden},
		{name: "foreign origin", token: token, origin: "https://evil.example", cookie: true, status: http.StatusForbidden},
		{name: "no session", token: token, status: http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "http://example.com/api/actions", strings.NewReader("{}"))
			if tt.cookie {
				r.AddCookie(cookie)
			}
			if tt.token != "" {
				r.Header.Set(CSRFHeader, tt.token)
			}
			if tt.origin != "" {
				r.Header.Set("Origin", tt.origin)
			}
			rec := httptest.NewRecorder()

			// act
			handler.ServeHTTP(rec, r)

			// assert
			assert.Equal(t, tt.status, rec.Code)
		})
	}
}

func withCookie(r *http.Request, c *http.Cookie) *http.Request {
	r.AddCookie(c)
	return r
}

func TestSafeRedirect(t *testing.T) {
	tests := map[string]string{
		"":                     "/",
		"/vocabulary":          "/vocabulary",
		"//evil.example":       "/",
		"https://evil.example": "/",
		"/a?b=c":               "/a?b=c",
	}
	for from, want := range tests {
		// act & assert
		assert.Equal(t, want, SafeRedirect(from), from)
	}
}

func TestLoginRateLimitByAddressBehindProxy(t *testing.T) {
	tests := []struct {
		name    string
		trusted bool
		want    error
	}{
		{name: "trusted proxy counts each client apart", trusted: true, want: ErrWrongPassword},
		{name: "untrusted proxy counts every client as the proxy", trusted: false, want: ErrRateLimited},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			svc, err := NewService(Config{
				Users: []string{"alice:alice-pw"}, SecretFile: filepath.Join(t.TempDir(), "session.key"), TTL: time.Hour,
				Secure: SecureAuto, TrustedProxy: tt.trusted,
			})
			require.NoError(t, err)
			from := func(client string, i int) error {
				r := httptest.NewRequest(http.MethodPost, "/login", http.NoBody)
				r.RemoteAddr = "172.18.0.2:5000"
				r.Header.Set("X-Forwarded-For", "203.0.113.9, "+client)
				_, loginErr := svc.Login(httptest.NewRecorder(), r, "user"+strconv.Itoa(i), "nope")
				return loginErr
			}
			for i := range loginBurst + 1 {
				_ = from("198.51.100.1", i)
			}

			// act
			other := from("198.51.100.2", loginBurst+1)

			// assert
			require.ErrorIs(t, other, tt.want)
		})
	}
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name    string
		trusted bool
		header  []string
		want    string
	}{
		{name: "untrusted ignores the header", trusted: false, header: []string{"198.51.100.7"}, want: "172.18.0.2"},
		{name: "trusted takes the last address", trusted: true, header: []string{"203.0.113.9, 198.51.100.7"}, want: "198.51.100.7"},
		{name: "trusted takes the last line", trusted: true, header: []string{"203.0.113.9", "198.51.100.7"}, want: "198.51.100.7"},
		{name: "trusted with a bad last address", trusted: true, header: []string{"203.0.113.9, 198.51.100.7:51234"}, want: "172.18.0.2"},
		{name: "trusted with no header", trusted: true, header: nil, want: "172.18.0.2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			svc := &Service{proxied: tt.trusted}
			r := httptest.NewRequest(http.MethodPost, "/login", http.NoBody)
			r.RemoteAddr = "172.18.0.2:5000"
			for _, line := range tt.header {
				r.Header.Add("X-Forwarded-For", line)
			}

			// act
			got := svc.clientIP(r)

			// assert
			assert.Equal(t, tt.want, got)
		})
	}
}
