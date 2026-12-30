package llm

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	caterr "github.com/penwyp/catmit/internal/errors"
)

var sessionID = newHistoryID()

func newHistoryID() string {
	var id [16]byte
	_, _ = rand.Read(id[:])
	return fmt.Sprintf("%x", id)
}

type historyEvent struct {
	Type        string          `json:"type"`
	Timestamp   time.Time       `json:"timestamp"`
	SessionID   string          `json:"session_id"`
	RequestID   string          `json:"request_id"`
	CWD         string          `json:"cwd"`
	Provider    string          `json:"provider"`
	Model       string          `json:"model,omitempty"`
	Host        string          `json:"host,omitempty"`
	Stream      bool            `json:"stream"`
	Messages    []chatMessage   `json:"messages"`
	Status      string          `json:"status,omitempty"`
	DurationMS  int64           `json:"duration_ms,omitempty"`
	HTTPStatus  int             `json:"http_status,omitempty"`
	RawRequest  json.RawMessage `json:"raw_request,omitempty"`
	RawResponse string          `json:"raw_response,omitempty"`
	Error       string          `json:"error,omitempty"`
}

type historyKey struct{}

type history struct {
	path    string
	started bool
	event   historyEvent
	key     string
	raw     strings.Builder
}

func historyPath() (string, error) {
	if path := os.Getenv("CATMIT_LLM_HISTORY"); path != "" {
		if path == "off" {
			return "", nil
		}
		return filepath.Abs(path)
	}
	dir := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(dir, "catmit", "history.jsonl"), nil
}

func (c *Client) beginHistory(ctx context.Context, system, user string, stream bool) (context.Context, *history) {
	path, err := historyPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, "catmit: cannot locate LLM history:", err)
	}
	if path == "" {
		return ctx, nil
	}
	cwd, _ := os.Getwd()
	e := historyEvent{
		Type: "request", Timestamp: time.Now().UTC(), SessionID: sessionID, RequestID: newHistoryID(),
		CWD: cwd, Stream: stream, Messages: []chatMessage{{Role: "system", Content: system}, {Role: "user", Content: user}},
	}
	var endpoint, key string
	switch p := c.provider.(type) {
	case *OpenAICompatibleProvider:
		e.Provider, e.Model, endpoint, key = "openai-compatible", p.model, p.apiURL, p.apiKey
	case *AzureOpenAIProvider:
		e.Provider, e.Model, endpoint, key = "azure", p.deployment, p.baseURL, p.apiKey
	case *AnthropicProvider:
		e.Provider, e.Model, endpoint, key = "anthropic", p.model, p.apiURL, p.apiKey
	case *GeminiProvider:
		e.Provider, e.Model, endpoint, key = "gemini", p.model, p.apiURL, p.apiKey
	case *OllamaProvider:
		e.Provider, e.Model, endpoint = "ollama", p.model, p.apiURL
	case *CLIProvider:
		e.Provider, e.Model, key = "cli", p.toolName, os.Getenv("CATMIT_LLM_API_KEY")
	default:
		e.Provider = "custom"
	}
	if u, err := url.Parse(endpoint); err == nil {
		e.Host = u.Host
	}
	h := &history{path: path, event: e, key: key}
	if endpoint == "" {
		h.request(nil)
	}
	return context.WithValue(ctx, historyKey{}, h), h
}

func (h *history) redact(s string) string {
	if h.key == "" {
		return s
	}
	return strings.ReplaceAll(s, h.key, "[REDACTED]")
}

func (h *history) request(body []byte) {
	h.started = true
	if len(body) > 0 && h.key != "" {
		// A diff can contain the key with JSON escapes.
		encoded, _ := json.Marshal(h.key)
		escapedKey := encoded[1 : len(encoded)-1]
		if bytes.Contains(body, escapedKey) {
			body = bytes.ReplaceAll(body, escapedKey, []byte("[REDACTED]"))
			if !json.Valid(body) {
				body = nil
			}
		}
	}
	h.event.RawRequest = body
	h.write()
	h.event.RawRequest = nil
	h.event.Messages = nil
}

func (h *history) write() {
	if err := h.appendEvent(); err != nil {
		fmt.Fprintln(os.Stderr, "catmit: cannot append LLM history:", err)
	}
}

func (h *history) appendEvent() error {
	if err := os.MkdirAll(filepath.Dir(h.path), 0700); err != nil {
		return err
	}
	// Never follow a symlink or write prompts to a shared file.
	if info, err := os.Lstat(h.path); err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", h.path)
	}
	file, err := os.OpenFile(h.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	current, err := os.Lstat(h.path)
	if err != nil {
		return err
	}
	if !os.SameFile(info, current) || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("%s must be a private regular file (0600)", h.path)
	}
	for i := range h.event.Messages {
		h.event.Messages[i].Content = h.redact(h.event.Messages[i].Content)
	}
	// Encode the entire line in one append so concurrent commands can share it.
	enc := json.NewEncoder(file)
	enc.SetEscapeHTML(false)
	return enc.Encode(h.event)
}

// Capture only the body consumed by the provider, never headers or URL credentials.
// The provider owns the buffer until it returns or closes both stream channels.
func doCompletion(client *http.Client, req *http.Request, body []byte) (*http.Response, error) {
	h, _ := req.Context().Value(historyKey{}).(*history)
	if h == nil {
		return client.Do(req)
	}
	h.request(body)
	resp, err := client.Do(req)
	if err == nil {
		h.event.HTTPStatus = resp.StatusCode
		resp.Body = struct {
			io.Reader
			io.Closer
		}{io.TeeReader(resp.Body, &h.raw), resp.Body}
	}
	return resp, err
}

func (h *history) finish(ctx context.Context, content string, err error) {
	if h == nil {
		return
	}
	if !h.started {
		// The provider may reject the request before it reaches the transport.
		h.request(nil)
	}
	e := &h.event
	e.Type = "response"
	e.DurationMS = time.Since(e.Timestamp).Milliseconds()
	e.Timestamp = time.Now().UTC()
	e.Messages = []chatMessage{{Role: "assistant", Content: content}}
	e.RawResponse = h.redact(h.raw.String())
	e.Status = "ok"
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, caterr.ErrLLMTimeout):
		e.Status = "timeout"
	case errors.Is(err, context.Canceled):
		e.Status = "cancelled"
	case err != nil:
		e.Status = "error"
	}
	if err != nil {
		// Network errors can include the full request URL, CLI errors can include stderr.
		e.Error = e.Status
		var ce *caterr.CatmitError
		if errors.As(err, &ce) {
			message, _, _ := strings.Cut(ce.Message, "endpoint:")
			message, _, _ = strings.Cut(message, "\n")
			e.Error = h.redact(strings.TrimSpace(message))
		}
	}
	h.write()
}

// Drain both channels before reporting an error. A provider may already have
// buffered content when it reports a failure, and the caller may exit on error.
func (h *history) recordStream(ctx context.Context, chunks <-chan string, failures <-chan error) (<-chan string, <-chan error) {
	out := make(chan string, cap(chunks))
	errs := make(chan error, 1)
	go func() {
		defer close(out)
		defer close(errs)
		var response strings.Builder
		var failure error
		for chunks != nil || failures != nil {
			select {
			case part, ok := <-chunks:
				if !ok {
					chunks = nil
					continue
				}
				response.WriteString(part)
				select {
				case out <- part:
				case <-ctx.Done():
				}
			case err, ok := <-failures:
				if !ok {
					failures = nil
				} else if err != nil {
					failure = err
				}
			}
		}
		h.finish(ctx, response.String(), failure)
		if failure != nil {
			errs <- failure
		}
	}()
	return out, errs
}
