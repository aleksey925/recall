package server

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/go-pkgz/lgr"
	"github.com/go-pkgz/rest"
	"github.com/go-pkgz/rest/logger"
	"github.com/go-pkgz/routegroup"

	"github.com/aleksey925/recall/internal/auth"
	"github.com/aleksey925/recall/internal/gzassets"
	"github.com/aleksey925/recall/internal/store"
)

//go:embed templates
var templateFiles embed.FS

var assets = gzassets.Sub(assetFiles, assetDir)

const (
	throttleLimit          = 64
	staticCacheTTL         = 365 * 24 * time.Hour
	defaultShutdownTimeout = 5 * time.Second
	readHeaderTimeout      = 5 * time.Second
	readTimeout            = 30 * time.Second
	writeTimeout           = 60 * time.Second
	idleTimeout            = 60 * time.Second
)

const contentSecurityPolicy = "default-src 'none'; base-uri 'none'; form-action 'self'; " +
	"frame-ancestors 'none'; connect-src 'self'; font-src 'self'; manifest-src 'self'; " +
	"style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; script-src 'self'; worker-src 'self'"

var gzipContentTypes = []string{
	"text/html", "text/css", "text/plain", "text/javascript",
	"application/javascript", "application/json", "image/svg+xml",
}

type Web struct {
	ListenAddr      string
	Version         string
	ShutdownTimeout time.Duration
	Auth            *auth.Service
	Store           *store.Store

	shell        *appShell
	plans        plans
	templates    *template.Template
	worker       []byte
	offlineLogin []byte
}

func (wb *Web) Run(ctx context.Context) error {
	if wb.ListenAddr == "" {
		return errors.New("listen address cannot be empty")
	}

	router, err := wb.router()
	if err != nil {
		return fmt.Errorf("make router: %w", err)
	}

	srv := &http.Server{
		Addr:              wb.ListenAddr,
		Handler:           router,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", wb.ListenAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", wb.ListenAddr, err)
	}
	log.Printf("[INFO] listening on %s", ln.Addr())

	serverErrors := make(chan error, 1)
	go func() { serverErrors <- srv.Serve(ln) }()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("server failed: %w", err)
	case <-ctx.Done():
		return wb.shutdown(ctx, srv)
	}
}

func (wb *Web) shutdown(ctx context.Context, srv *http.Server) error {
	timeout := wb.ShutdownTimeout
	if timeout <= 0 {
		timeout = defaultShutdownTimeout
	}
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		if closeErr := srv.Close(); closeErr != nil {
			log.Printf("[WARN] close the server: %v", closeErr)
		}
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	log.Printf("[INFO] server shutdown completed")
	return nil
}

func (wb *Web) router() (http.Handler, error) {
	if wb.Auth == nil || wb.Store == nil {
		return nil, errors.New("the server needs auth and a store")
	}
	shell, err := newAppShell(assets)
	if err != nil {
		return nil, fmt.Errorf("build app shell: %w", err)
	}
	wb.shell = shell
	if wb.templates, err = template.ParseFS(templateFiles, "templates/*.html"); err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}
	if wb.offlineLogin, err = wb.loginBytes(loginData{From: "/"}); err != nil {
		return nil, err
	}
	if wb.worker, err = wb.newWorker(); err != nil {
		return nil, fmt.Errorf("build the service worker: %w", err)
	}

	router := routegroup.New(http.NewServeMux())
	router.Use(rest.Trace, rest.Recoverer(lgr.Default()), securityHeaders(contentSecurityPolicy),
		rest.Gzip(gzipContentTypes...), rest.Throttle(throttleLimit),
		logger.New(logger.Log(lgr.Default()), logger.Prefix("[DEBUG]")).Handler, wb.Auth.Middleware)

	router.HandleFunc("GET /ping", pingHandler)
	router.With(rest.CacheControl(staticCacheTTL, wb.Version)).
		HandleFunc("GET /static/{version}/{path...}", wb.staticHandler)
	router.HandleFunc("GET /static/{version}/shell.html", wb.offlineShellHandler)
	router.HandleFunc("GET /static/{version}/login.html", wb.offlineLoginHandler)
	router.HandleFunc("GET /sw.js", wb.workerHandler)
	router.HandleFunc("GET /manifest.webmanifest", wb.manifestHandler)
	router.HandleFunc("GET /login", wb.loginPage)
	router.With(auth.CrossOrigin).HandleFunc("POST /login", wb.loginSubmit)

	router.HandleFunc("GET /api/me", wb.apiMe)
	router.HandleFunc("GET /api/offline/snapshot", wb.apiSnapshot)
	router.HandleFunc("GET /api/categories/{id}/learners", wb.withID(wb.apiLearners))
	router.HandleFunc("GET /api/images/{id}", wb.withID(wb.apiImage))
	router.HandleFunc("GET /api/categories/{id}/export.csv", wb.withID(wb.apiExport))

	mutating := router.With(wb.Auth.RequireCSRF)
	mutating.HandleFunc("POST /logout", wb.logout)
	mutating.HandleFunc("PATCH /api/settings", wb.apiSettings)
	mutating.HandleFunc("POST /api/categories", wb.apiCreateCategory)
	mutating.HandleFunc("PATCH /api/categories/{id}", wb.withID(wb.apiUpdateCategory))
	mutating.HandleFunc("DELETE /api/categories/{id}", wb.withID(wb.apiDeleteCategory))
	mutating.HandleFunc("POST /api/categories/{id}/clear", wb.withID(wb.undoable(store.UndoClearCategory, clearCategory)))
	mutating.HandleFunc("POST /api/categories/{id}/reset-progress", wb.withID(wb.undoable(store.UndoResetCategory, resetCategory)))
	mutating.HandleFunc("POST /api/categories/{id}/copy", wb.withID(wb.apiCopyCategory))
	mutating.HandleFunc("POST /api/words", wb.apiCreateWord)
	mutating.HandleFunc("PATCH /api/words/{id}", wb.withID(wb.apiUpdateWord))
	mutating.HandleFunc("DELETE /api/words/{id}", wb.withID(wb.undoable(store.UndoDeleteWord, deleteWord)))
	mutating.HandleFunc("POST /api/words/{id}/copy", wb.withID(wb.apiCopyWord))
	mutating.HandleFunc("POST /api/images", wb.apiUploadImage)
	mutating.HandleFunc("POST /api/undo/{id}", wb.apiUndo)
	mutating.HandleFunc("POST /api/actions", wb.apiActions)
	mutating.HandleFunc("POST /api/progress/reset", wb.apiResetProgress)
	mutating.HandleFunc("POST /api/import/plan", wb.apiImportPlan)
	mutating.HandleFunc("POST /api/import/apply", wb.apiImportApply)

	router.HandleFunc("GET /api/{path...}", func(w http.ResponseWriter, _ *http.Request) {
		auth.WriteError(w, http.StatusNotFound, "not_found", "not found")
	})
	router.HandleFunc("GET /{path...}", wb.shellHandler)
	return router, nil
}

func (wb *Web) staticHandler(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("version") != wb.shell.version {
		http.NotFound(w, r)
		return
	}
	name := r.PathValue("path")
	if name == "" || !assets.Has(name) {
		http.NotFound(w, r)
		return
	}
	assets.ServeFile(w, r, name)
}

func (wb *Web) staticBase() string { return "/static/" + wb.shell.version }

func pingHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if _, err := w.Write([]byte("pong")); err != nil {
		log.Printf("[DEBUG] write ping response: %v", err)
	}
}

func securityHeaders(policy string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("Referrer-Policy", "same-origin")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Cross-Origin-Resource-Policy", "same-origin")
			h.Set("Content-Security-Policy", policy)
			next.ServeHTTP(w, r)
		})
	}
}
