package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func readHistory(t *testing.T, path string) []historyEvent {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NotContains(t, string(data), "private-api-key")
	require.NotContains(t, string(data), "private-query")
	var events []historyEvent
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		var e historyEvent
		require.NoError(t, json.Unmarshal([]byte(line), &e))
		events = append(events, e)
	}
	return events
}

func TestHistoryPairsFullRequestsAndResponses(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CATMIT_LLM_HISTORY", "")
	t.Setenv("XDG_STATE_HOME", dir)
	path := filepath.Join(dir, "catmit", "history.jsonl")
	const normal = `{"choices":[{"message":{"content":"feat: normal"}}]}`
	const partial = "data: {\"choices\":[{\"delta\":{\"content\":\"fix: first\\n\\n\"}}]}\n\n" +
		"data: {\"choices\":[{\"delta\":{\"content\":\"Co-authored-by: Copilot\"}}]}\n\n" +
		"data: {\"error\":{\"message\":\"interrupted\"}}\n\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			w.WriteHeader(400)
			return
		}
		if req.Stream {
			_, _ = io.WriteString(w, partial)
		} else {
			_, _ = io.WriteString(w, normal)
		}
	}))
	defer srv.Close()
	t.Setenv("CATMIT_LLM_PROVIDER", "")
	t.Setenv("CATMIT_LLM_API_KEY", "private-api-key")
	t.Setenv("CATMIT_LLM_API_URL", srv.URL+"?key=private-query")
	t.Setenv("CATMIT_LLM_MODEL", "test-model")
	client := NewClient(nil)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	longPrompt := strings.Repeat("多行 diff\n", 10000)
	result, err := client.GetCommitMessage(ctx, "rules", longPrompt)
	require.NoError(t, err)
	require.Equal(t, "feat: normal", result)
	chunks, failures := client.GetCommitMessageStream(ctx, "rules", "private-api-key")
	var got string
	for part := range chunks {
		got += part
	}
	require.Error(t, <-failures)
	require.Equal(t, "fix: first\n\nCo-authored-by: Copilot", got)

	events := readHistory(t, path)
	require.Len(t, events, 4)
	for i := 0; i < len(events); i += 2 {
		req, resp := events[i], events[i+1]
		require.Equal(t, "request", req.Type)
		require.Equal(t, "response", resp.Type)
		require.NotEmpty(t, req.RequestID)
		require.Equal(t, req.RequestID, resp.RequestID)
		require.Equal(t, "test-model", req.Model)
		require.Equal(t, 200, resp.HTTPStatus)
		require.Equal(t, "assistant", resp.Messages[0].Role)
		var payload chatRequest
		require.NoError(t, json.Unmarshal(req.RawRequest, &payload))
		require.Equal(t, req.Messages, payload.Messages)
		require.Equal(t, req.Stream, payload.Stream)
	}
	require.NotEqual(t, events[0].RequestID, events[2].RequestID)
	require.Equal(t, events[0].SessionID, events[2].SessionID)
	require.Equal(t, longPrompt, events[0].Messages[1].Content)
	require.Equal(t, "ok", events[1].Status)
	require.Equal(t, normal, events[1].RawResponse)
	require.Equal(t, result, events[1].Messages[0].Content)
	require.Equal(t, "error", events[3].Status)
	require.Equal(t, partial, events[3].RawResponse)
	require.Equal(t, got, events[3].Messages[0].Content)
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0600), info.Mode().Perm())
}

func TestHistoryCancelledStream(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.jsonl")
	t.Setenv("CATMIT_LLM_HISTORY", path)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"first\"}}]}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()
	t.Setenv("CATMIT_LLM_API_KEY", "private-api-key")
	t.Setenv("CATMIT_LLM_API_URL", srv.URL)
	t.Setenv("CATMIT_LLM_PROVIDER", "")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	chunks, failures := NewClient(nil).GetCommitMessageStream(ctx, "", "prompt")
	require.Equal(t, "first", <-chunks)
	require.Len(t, readHistory(t, path), 1)
	cancel()
	for range failures {
	}
	events := readHistory(t, path)
	require.Len(t, events, 2)
	require.Equal(t, "cancelled", events[1].Status)
	require.Equal(t, "first", events[1].Messages[0].Content)
}
