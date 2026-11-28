package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"

	"github.com/aleksey925/recall/internal/gzassets"
)

const appDir = "app"

const appManifest = appDir + "/manifest.json"

type manifestChunk struct {
	File    string   `json:"file"`
	IsEntry bool     `json:"isEntry"`
	CSS     []string `json:"css"`
}

type appShell struct {
	version string
	page    []byte
}

const shellTemplate = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<meta name="color-scheme" content="light dark">
<title>Recall</title>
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
	base := "/static/" + version + "/" + appDir + "/"
	data := struct {
		Version string
		Entry   string
		CSS     []string
	}{Version: version, Entry: base + entry.File}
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
	return &appShell{version: version, page: buf.Bytes()}, nil
}

func (wb *Web) shellHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if _, err := w.Write(wb.shell.page); err != nil {
		log.Printf("[DEBUG] write app shell: %v", err)
	}
}
