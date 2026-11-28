package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	tokenSep       = "|"
	tokenParts     = 4
	nonceLen       = 16
	secretLen      = 32
	secretFileMode = 0o600
)

var b64 = base64.RawURLEncoding

var unknownEpoch = []byte("recall/unknown-user")

type token struct {
	user   string
	expiry time.Time
	nonce  string
}

func newNonce() string {
	nonce := make([]byte, nonceLen)
	_, _ = rand.Read(nonce)
	return b64.EncodeToString(nonce)
}

func (s *Service) sign(user string, expiry time.Time, nonce string) string {
	payload := b64.EncodeToString([]byte(user)) + tokenSep + strconv.FormatInt(expiry.Unix(), 10) + tokenSep + nonce
	return payload + tokenSep + b64.EncodeToString(s.mac("session", payload, user))
}

func (s *Service) parse(value string, now time.Time) (token, bool) {
	parts := strings.Split(value, tokenSep)
	if len(parts) != tokenParts {
		return token{}, false
	}
	name, err := b64.DecodeString(parts[0])
	if err != nil {
		return token{}, false
	}
	payload := strings.Join(parts[:3], tokenSep)
	got, err := b64.DecodeString(parts[3])
	if err != nil || !hmac.Equal(got, s.mac("session", payload, string(name))) {
		return token{}, false
	}
	unix, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return token{}, false
	}
	expiry := time.Unix(unix, 0)
	if !expiry.After(now) {
		return token{}, false
	}
	return token{user: string(name), expiry: expiry, nonce: parts[2]}, true
}

func (s *Service) mac(purpose, payload, user string) []byte {
	epoch := unknownEpoch
	if cred, ok := s.users[user]; ok {
		epoch = cred.epoch()
	}
	sum := sha256.Sum256(epoch)
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte("recall/" + purpose + tokenSep))
	mac.Write([]byte(payload))
	mac.Write(sum[:])
	return mac.Sum(nil)
}

func (s *Service) session(r *http.Request) (token, bool) {
	cookie, err := r.Cookie(s.cookieName(r))
	if err != nil {
		return token{}, false
	}
	return s.parse(cookie.Value, s.now())
}

func (s *Service) issue(w http.ResponseWriter, r *http.Request, user, nonce string) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure is set for https, and plain http has no secure cookie
		Name:     s.cookieName(r),
		Value:    s.sign(user, s.now().Add(s.ttl), nonce),
		Path:     "/",
		HttpOnly: true,
		Secure:   s.secureFor(r),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(s.ttl / time.Second),
	})
}

func loadSecret(file string) []byte {
	if key, ok := readSecretFile(file); ok {
		return key
	}
	key := make([]byte, secretLen)
	_, _ = rand.Read(key)
	if err := writeSecretFile(file, key); err != nil {
		log.Printf("[WARN] cannot keep the session key in %s (%v), every restart signs everyone out", file, err)
	}
	return key
}

func readSecretFile(path string) ([]byte, bool) {
	raw, err := os.ReadFile(path) //nolint:gosec // the path is operator supplied configuration
	if err != nil {
		return nil, false
	}
	if info, statErr := os.Stat(path); statErr == nil && info.Mode().Perm()&0o077 != 0 {
		log.Printf("[WARN] the session key file %s is readable by other users, chmod it to 0600", path)
	}
	key, err := hex.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(key) < secretLen {
		log.Printf("[WARN] the session key file %s does not hold a usable key, making a new one", path)
		return nil, false
	}
	return key, true
}

func writeSecretFile(path string, key []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create directory %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create a temp file in %s: %w", dir, err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if err = tmp.Chmod(secretFileMode); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod %s: %w", tmp.Name(), err)
	}
	if _, err = tmp.WriteString(hex.EncodeToString(key) + "\n"); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write %s: %w", tmp.Name(), err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", tmp.Name(), err)
	}
	if err = os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("rename to %s: %w", path, err)
	}
	return nil
}
