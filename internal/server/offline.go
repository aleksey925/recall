package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/aleksey925/recall/internal/theme"
)

const workerAsset = "sw/sw.js"

type workerConfig struct {
	Build  string   `json:"build"`
	Shell  string   `json:"shell"`
	Login  string   `json:"login"`
	Assets []string `json:"assets"`
}

func (wb *Web) offlineShellURL() string { return wb.staticBase() + "/shell.html" }

func (wb *Web) newWorker() ([]byte, error) {
	names, err := assets.Names(".")
	if err != nil {
		return nil, fmt.Errorf("list the assets: %w", err)
	}
	list := make([]string, 0, len(names)+1)
	for _, name := range names {
		if name == appManifest || name == appDir+"/index.html" || strings.HasPrefix(name, "sw/") {
			continue
		}
		list = append(list, wb.staticBase()+"/"+name)
	}
	list = append(list, wb.offlineShellURL(), wb.staticBase()+"/login.html")
	worker, err := assets.ReadFile(workerAsset)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", workerAsset, err)
	}
	build := sha256.Sum256([]byte(wb.Version + "\n" + wb.shell.version + "\n" + string(worker)))
	config, err := json.Marshal(workerConfig{
		Build: hex.EncodeToString(build[:6]), Shell: wb.offlineShellURL(), Login: wb.staticBase() + "/login.html", Assets: list,
	})
	if err != nil {
		return nil, fmt.Errorf("encode the worker config: %w", err)
	}
	return slices.Concat([]byte("self.recallOffline = "), config, []byte(";\n"), worker), nil
}

func (wb *Web) workerHandler(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "text/javascript; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, "sw.js", time.Time{}, bytes.NewReader(wb.worker))
}

type manifestIcon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type"`
	Purpose string `json:"purpose"`
}

type webManifest struct {
	Name            string         `json:"name"`
	ShortName       string         `json:"short_name"`
	StartURL        string         `json:"start_url"`
	Scope           string         `json:"scope"`
	Display         string         `json:"display"`
	ThemeColor      string         `json:"theme_color"`
	BackgroundColor string         `json:"background_color"`
	Icons           []manifestIcon `json:"icons"`
}

func (wb *Web) manifestHandler(w http.ResponseWriter, _ *http.Request) {
	base := wb.staticBase() + "/icons/"
	bar := theme.Get(theme.Light).Color("bg")
	writeManifest(w, webManifest{
		Name: "Recall", ShortName: "Recall", StartURL: "/", Scope: "/", Display: "standalone",
		ThemeColor: bar, BackgroundColor: bar,
		Icons: []manifestIcon{
			{Src: base + "favicon-48.png", Sizes: "48x48", Type: "image/png", Purpose: "any"},
			{Src: base + "icon-192.png", Sizes: "192x192", Type: "image/png", Purpose: "any"},
			{Src: base + "icon-512.png", Sizes: "512x512", Type: "image/png", Purpose: "any"},
			{Src: base + "icon-maskable-192.png", Sizes: "192x192", Type: "image/png", Purpose: "maskable"},
			{Src: base + "icon-maskable-512.png", Sizes: "512x512", Type: "image/png", Purpose: "maskable"},
		},
	})
}

func writeManifest(w http.ResponseWriter, m webManifest) {
	body, err := json.Marshal(m)
	if err != nil {
		http.Error(w, "cannot build the manifest", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
	_, _ = w.Write(body)
}
