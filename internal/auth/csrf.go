package auth

import (
	"crypto/hmac"
	"encoding/json"
	"net/http"
)

func (s *Service) CSRFToken(r *http.Request) string {
	tok, ok := r.Context().Value(sessionKey{}).(token)
	if !ok {
		return ""
	}
	return b64.EncodeToString(s.mac("csrf", tok.nonce, tok.user))
}

func (s *Service) RequireCSRF(next http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		WriteError(w, http.StatusForbidden, "csrf", "cross-origin request blocked")
	}))
	checked := protection.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := User(r); !ok {
			WriteError(w, http.StatusUnauthorized, "unauthorized", "sign in first")
			return
		}
		want := s.CSRFToken(r)
		got := r.Header.Get(CSRFHeader)
		if got == "" || !hmac.Equal([]byte(got), []byte(want)) {
			WriteError(w, http.StatusForbidden, "csrf", "missing or stale CSRF token")
			return
		}
		next.ServeHTTP(w, r)
	}))
	return checked
}

func CrossOrigin(next http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "cross-origin request blocked", http.StatusForbidden)
	}))
	return protection.Handler(next)
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteFieldError(w, status, code, message, "")
}

func WriteFieldError(w http.ResponseWriter, status int, code, message, field string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]apiError{"error": {Code: code, Message: message, Field: field}})
}
