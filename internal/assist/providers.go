package assist

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

const (
	maxAnswerBytes  = 1 << 20
	maxErrorRunes   = 300
	anthropicTokens = 16000
)

type protocol int

const (
	openAIProtocol protocol = iota
	anthropicProtocol
)

type preset struct {
	protocol protocol
	baseURL  string
}

var presets = map[string]preset{
	"openai":     {openAIProtocol, "https://api.openai.com/v1"},
	"anthropic":  {anthropicProtocol, "https://api.anthropic.com/v1"},
	"qwen":       {openAIProtocol, "https://dashscope-intl.aliyuncs.com/compatible-mode/v1"},
	"deepseek":   {openAIProtocol, "https://api.deepseek.com/v1"},
	"gemini":     {openAIProtocol, "https://generativelanguage.googleapis.com/v1beta/openai"},
	"mistral":    {openAIProtocol, "https://api.mistral.ai/v1"},
	"xai":        {openAIProtocol, "https://api.x.ai/v1"},
	"groq":       {openAIProtocol, "https://api.groq.com/openai/v1"},
	"openrouter": {openAIProtocol, "https://openrouter.ai/api/v1"},
	"together":   {openAIProtocol, "https://api.together.xyz/v1"},
	"fireworks":  {openAIProtocol, "https://api.fireworks.ai/inference/v1"},
	"moonshot":   {openAIProtocol, "https://api.moonshot.ai/v1"},
	"zhipu":      {openAIProtocol, "https://open.bigmodel.cn/api/paas/v4"},
	"ollama":     {openAIProtocol, "http://localhost:11434/v1"},
	"lmstudio":   {openAIProtocol, "http://localhost:1234/v1"},
	"custom":     {openAIProtocol, ""},
}

type Config struct {
	Provider  string
	Model     string
	APIKey    string
	BaseURL   string
	Timeout   time.Duration
	PromptDir string
}

func Providers() []string {
	names := make([]string, 0, len(presets))
	for name := range presets {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func New(cfg Config) (*Assistant, error) {
	p, ok := presets[cfg.Provider]
	switch {
	case !ok:
		return nil, fmt.Errorf("unknown AI provider %q, known: %s", cfg.Provider, strings.Join(Providers(), ", "))
	case cfg.Model == "":
		return nil, errors.New("the AI provider needs a model")
	}
	base := cfg.BaseURL
	if base == "" {
		base = p.baseURL
	}
	if base == "" {
		return nil, fmt.Errorf("the AI provider %q needs a base URL", cfg.Provider)
	}
	prompts := []fs.FS{builtin}
	if cfg.PromptDir != "" {
		if err := initPrompts(cfg.PromptDir); err != nil {
			return nil, fmt.Errorf("the AI prompt folder: %w", err)
		}
		prompts = []fs.FS{os.DirFS(cfg.PromptDir), builtin}
	}
	c := &client{http: &http.Client{Timeout: cfg.Timeout}, base: strings.TrimRight(base, "/"), key: cfg.APIKey, model: cfg.Model}
	if p.protocol == anthropicProtocol {
		return &Assistant{complete: c.anthropic, prompts: prompts}, nil
	}
	return &Assistant{complete: c.openAI, prompts: prompts}, nil
}

func initPrompts(dir string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return nil
	}
	return os.CopyFS(dir, builtin)
}

type client struct {
	http  *http.Client
	base  string
	key   string
	model string
}

func (c *client) openAI(ctx context.Context, system, user string) (string, error) {
	header := http.Header{}
	if c.key != "" {
		header.Set("Authorization", "Bearer "+c.key)
	}
	body := map[string]any{
		"model": c.model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
	}
	var res struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := c.post(ctx, "/chat/completions", header, body, &res); err != nil {
		return "", err
	}
	if len(res.Choices) == 0 {
		return "", ErrAnswer
	}
	return res.Choices[0].Message.Content, nil
}

func (c *client) anthropic(ctx context.Context, system, user string) (string, error) {
	header := http.Header{}
	header.Set("X-Api-Key", c.key)
	header.Set("Anthropic-Version", "2023-06-01")
	body := map[string]any{
		"model":      c.model,
		"max_tokens": anthropicTokens,
		"system":     system,
		"messages":   []map[string]string{{"role": "user", "content": user}},
	}
	var res struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		StopReason string `json:"stop_reason"`
	}
	if err := c.post(ctx, "/messages", header, body, &res); err != nil {
		return "", err
	}
	if res.StopReason == "refusal" {
		return "", errors.New("the AI service refused to answer")
	}
	var text strings.Builder
	for _, block := range res.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}
	return text.String(), nil
}

func (c *client) post(ctx context.Context, path string, header http.Header, body, out any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encode the request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("make the request: %w", err)
	}
	req.Header = header
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("call the AI service: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswerBytes))
	if err != nil {
		return fmt.Errorf("read the AI service answer: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("the AI service answered %d: %s", resp.StatusCode, errorMessage(raw))
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("%w: %w", ErrAnswer, err)
	}
	return nil
}

func errorMessage(raw []byte) string {
	var body struct {
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(raw, &body) == nil && len(body.Error) > 0 {
		var nested struct {
			Message string `json:"message"`
		}
		var plain string
		switch {
		case json.Unmarshal(body.Error, &nested) == nil && nested.Message != "":
			return nested.Message
		case json.Unmarshal(body.Error, &plain) == nil && plain != "":
			return plain
		}
	}
	text := []rune(strings.TrimSpace(string(raw)))
	return string(text[:min(len(text), maxErrorRunes)])
}
