package auth

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
)

const (
	SecureAuto   = "auto"
	SecureAlways = "always"
	SecureNever  = "never"
)

const (
	CookieName       = "recall_session"
	SecureCookieName = "__Host-recall_session"
	CSRFHeader       = "X-CSRF-Token"
)

var (
	ErrWrongPassword = errors.New("wrong username or password")
	ErrRateLimited   = errors.New("too many attempts")
)

var publicPrefixes = []string{"/login", "/static", "/ping", "/sw.js", "/manifest.webmanifest"}

type Config struct {
	Users        []string
	UsersFile    string
	SecretFile   string
	TTL          time.Duration
	Secure       string
	TrustedProxy bool
}

type Service struct {
	users   map[string]credential
	dummy   func() []byte
	secret  []byte
	ttl     time.Duration
	secure  string
	proxied bool
	limiter *limiter
	now     func() time.Time
}

func NewService(cfg Config) (*Service, error) {
	spec := strings.Join(cfg.Users, ",")
	if cfg.UsersFile != "" {
		data, err := os.ReadFile(cfg.UsersFile)
		if err != nil {
			return nil, fmt.Errorf("read the users file: %w", err)
		}
		spec += "\n" + string(data)
	}
	users, err := parseUsers(spec)
	if err != nil {
		return nil, err
	}
	if len(users) == 0 {
		return nil, errors.New("no users configured, set --auth.users or --auth.users-file")
	}
	if !slices.Contains([]string{SecureAuto, SecureAlways, SecureNever}, cfg.Secure) {
		return nil, fmt.Errorf("unknown secure mode %q", cfg.Secure)
	}
	if cfg.TTL <= 0 {
		return nil, errors.New("the session lifetime must be positive")
	}
	for _, name := range plainUsers(users) {
		log.Printf("[WARN] user %q has a plain password in the configuration, which is meant for make run only; "+
			"put a bcrypt hash from recall hash there instead", name)
	}
	return &Service{
		users:   users,
		dummy:   dummyHash(users),
		secret:  loadSecret(cfg.SecretFile),
		ttl:     cfg.TTL,
		secure:  cfg.Secure,
		proxied: cfg.TrustedProxy,
		limiter: newLimiter(time.Now()),
		now:     time.Now,
	}, nil
}

func (s *Service) SetClock(now func() time.Time) { s.now = now }

type userKey struct{}

type sessionKey struct{}

func (s *Service) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if tok, ok := s.session(r); ok {
			if tok.expiry.Sub(s.now()) < s.ttl/2 && !isPublic(r.URL.Path) {
				s.issue(w, r, tok.user, tok.nonce)
			}
			ctx := context.WithValue(context.WithValue(r.Context(), userKey{}, tok.user), sessionKey{}, tok)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		if isPublic(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			WriteError(w, http.StatusUnauthorized, "unauthorized", "sign in first")
			return
		}
		http.Redirect(w, r, "/login?from="+url.QueryEscape(r.URL.RequestURI()), http.StatusFound)
	})
}

func User(r *http.Request) (string, bool) {
	user, ok := r.Context().Value(userKey{}).(string)
	return user, ok
}

func isPublic(path string) bool {
	for _, prefix := range publicPrefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

func (s *Service) Login(w http.ResponseWriter, r *http.Request, user, password string) (time.Duration, error) {
	now := s.now()
	keys := []string{"ip:" + s.clientIP(r), "user:" + user}
	allowed := true
	for _, key := range keys {
		allowed = s.limiter.allow(key, now) && allowed
	}
	if !allowed {
		return s.limiter.retryAfter(keys, now), ErrRateLimited
	}
	if !s.Check(user, password) {
		for _, key := range keys {
			s.limiter.failed(key, now)
		}
		return 0, ErrWrongPassword
	}
	for _, key := range keys {
		s.limiter.reset(key)
	}
	s.issue(w, r, user, newNonce())
	return 0, nil
}

func (s *Service) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure is set for https, and plain http has no secure cookie
		Name:     s.cookieName(r),
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   s.secureFor(r),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}

func (s *Service) clientIP(r *http.Request) string {
	if s.proxied {
		parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		for _, part := range slices.Backward(parts) {
			if addr := strings.TrimSpace(part); net.ParseIP(addr) != nil {
				return addr
			}
		}
		if addr := strings.TrimSpace(r.Header.Get("X-Real-IP")); net.ParseIP(addr) != nil {
			return addr
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (s *Service) secureFor(r *http.Request) bool {
	switch s.secure {
	case SecureAlways:
		return true
	case SecureNever:
		return false
	}
	if r.TLS != nil {
		return true
	}
	proto, _, _ := strings.Cut(r.Header.Get("X-Forwarded-Proto"), ",")
	return strings.EqualFold(strings.TrimSpace(proto), "https")
}

func (s *Service) cookieName(r *http.Request) string {
	if s.secureFor(r) {
		return SecureCookieName
	}
	return CookieName
}
func SafeRedirect(from string) string {
	if from == "" || !strings.HasPrefix(from, "/") {
		return "/"
	}
	if strings.HasPrefix(from, "//") || strings.HasPrefix(from, `/\`) {
		return "/"
	}
	if strings.ContainsAny(from, "\r\n\x00") {
		return "/"
	}

	parsed, err := url.Parse(from)
	if err != nil || parsed.Scheme != "" || parsed.Opaque != "" || parsed.Host != "" || parsed.User != nil {
		return "/"
	}
	res := parsed.EscapedPath()
	if !strings.HasPrefix(res, "/") {
		return "/"
	}
	if parsed.RawQuery != "" {
		res += "?" + parsed.RawQuery
	}
	if parsed.Fragment != "" {
		res += "#" + parsed.EscapedFragment()
	}
	return res
}
