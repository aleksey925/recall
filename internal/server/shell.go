package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"

	"github.com/aleksey925/recall/internal/gzassets"
	"github.com/aleksey925/recall/internal/theme"
)

const appDir = "app"

const appManifest = appDir + "/manifest.json"

const immutableCache = "public, max-age=31536000, immutable"

type manifestChunk struct {
	File    string   `json:"file"`
	IsEntry bool     `json:"isEntry"`
	CSS     []string `json:"css"`
}

type appShell struct {
	version string
	page    []byte
	entry   string
	css     []string
}

const shellTemplate = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<meta name="color-scheme" content="light dark">
<meta name="theme-color" content="{{.LightBar}}" media="(prefers-color-scheme: light)">
<meta name="theme-color" content="{{.DarkBar}}" media="(prefers-color-scheme: dark)">
<meta name="apple-mobile-web-app-capable" content="yes">
<meta name="mobile-web-app-capable" content="yes">
<meta name="apple-mobile-web-app-status-bar-style" content="default">
<meta name="apple-mobile-web-app-title" content="recall">
<title>recall</title>
<link rel="icon" href="{{.Static}}/favicon.ico" sizes="48x48">
<link rel="icon" href="{{.Static}}/favicon.svg" type="image/svg+xml">
<link rel="apple-touch-icon" href="{{.Static}}/icons/apple-touch-icon.png">
<link rel="manifest" href="/manifest.webmanifest">
<script src="{{.Static}}/boot/theme.js"></script>
{{range .CSS}}<link rel="stylesheet" href="{{.}}">
{{end}}<script type="module" src="{{.Entry}}"></script>
</head>
<body>
<div id="recall-root" data-version="{{.Version}}"></div>
</body>
</html>
`

func newAppShell(files gzassets.Files) (*appShell, error) {
	raw, err := files.ReadFile(appManifest)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", appManifest, err)
	}
	var chunks map[string]manifestChunk
	if err = json.Unmarshal(raw, &chunks); err != nil {
		return nil, fmt.Errorf("parse %s: %w", appManifest, err)
	}
	var entry *manifestChunk
	for _, chunk := range chunks {
		if chunk.IsEntry {
			entry = &chunk
			break
		}
	}
	if entry == nil {
		return nil, fmt.Errorf("%s names no entry chunk", appManifest)
	}

	version, err := files.Digest(".")
	if err != nil {
		return nil, fmt.Errorf("digest the assets: %w", err)
	}
	static := "/static/" + version
	base := static + "/" + appDir + "/"
	data := struct {
		Version, Static, Entry, LightBar, DarkBar string
		CSS                                       []string
	}{
		Version: version, Static: static, Entry: base + entry.File,
		LightBar: theme.Get(theme.Light).Color("bg"), DarkBar: theme.Get(theme.Dark).Color("bg"),
	}
	for _, href := range entry.CSS {
		data.CSS = append(data.CSS, base+href)
	}

	tmpl, err := template.New("shell").Parse(shellTemplate)
	if err != nil {
		return nil, fmt.Errorf("parse shell template: %w", err)
	}
	var buf bytes.Buffer
	if err = tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("render shell: %w", err)
	}
	return &appShell{version: version, page: buf.Bytes(), entry: data.Entry, css: data.CSS}, nil
}

func (wb *Web) shellHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if _, err := w.Write(wb.shell.page); err != nil {
		log.Printf("[DEBUG] write app shell: %v", err)
	}
}

func (wb *Web) offlineShellHandler(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("version") != wb.shell.version {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", immutableCache)
	if _, err := w.Write(wb.shell.page); err != nil {
		log.Printf("[DEBUG] write the offline shell: %v", err)
	}
}
