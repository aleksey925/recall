package server

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/aleksey925/recall/internal/auth"
	"github.com/aleksey925/recall/internal/store"
	"github.com/aleksey925/recall/internal/theme"
)

const (
	msgWrongPassword = "Wrong username or password"
	maxLoginField    = 200
)

type loginData struct {
	Static   string
	LightBar string
	DarkBar  string
	From     string
	Username string
	Error    string
}

func (wb *Web) loginBytes(data loginData) ([]byte, error) {
	data.Static = wb.staticBase()
	data.LightBar = theme.Get(theme.Light).Color("bg")
	data.DarkBar = theme.Get(theme.Dark).Color("bg")
	var buf bytes.Buffer
	if err := wb.templates.ExecuteTemplate(&buf, "login.html", data); err != nil {
		return nil, fmt.Errorf("render the sign-in page: %w", err)
	}
	return buf.Bytes(), nil
}

func (wb *Web) offlineLoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("version") != wb.shell.version {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", immutableCache)
	_, _ = w.Write(wb.offlineLogin)
}

func (wb *Web) renderLogin(w http.ResponseWriter, status int, data loginData) {
	page, err := wb.loginBytes(data)
	if err != nil {
		log.Printf("[ERROR] %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	buf := bytes.NewBuffer(page)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if _, err := buf.WriteTo(w); err != nil {
		log.Printf("[DEBUG] write the sign-in page: %v", err)
	}
}

func (wb *Web) loginPage(w http.ResponseWriter, r *http.Request) {
	from := auth.SafeRedirect(r.URL.Query().Get("from"))
	if _, ok := auth.User(r); ok {
		http.Redirect(w, r, from, http.StatusFound) //nolint:gosec // SafeRedirect keeps only a path of this site
		return
	}
	wb.renderLogin(w, http.StatusOK, loginData{From: from})
}

func (wb *Web) loginSubmit(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBody)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	user := strings.TrimSpace(r.PostFormValue("username"))
	password := r.PostFormValue("password")
	data := loginData{From: auth.SafeRedirect(r.PostFormValue("from")), Username: user}
	if len(user) > maxLoginField || len(password) > maxLoginField {
		data.Error = msgWrongPassword
		wb.renderLogin(w, http.StatusUnauthorized, data)
		return
	}

	wait, err := wb.Auth.Login(w, r, user, password)
	switch {
	case errors.Is(err, auth.ErrRateLimited):
		minutes := int(math.Ceil(wait.Minutes()))
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
		data.Error = "Too many attempts, try again in " + strconv.Itoa(minutes) + " min"
		wb.renderLogin(w, http.StatusTooManyRequests, data)
		return
	case err != nil:
		data.Error = msgWrongPassword
		wb.renderLogin(w, http.StatusUnauthorized, data)
		return
	}
	if err = wb.Store.Tx(r.Context(), func(tx *store.Tx) error { return tx.EnsureSettings(user) }); err != nil {
		log.Printf("[ERROR] create the settings of %s: %v", user, err)
	}
	http.Redirect(w, r, data.From, http.StatusSeeOther)
}

func (wb *Web) logout(w http.ResponseWriter, r *http.Request) {
	wb.Auth.Logout(w, r)
	w.WriteHeader(http.StatusNoContent)
}
