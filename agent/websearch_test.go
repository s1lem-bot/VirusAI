package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Autumn-27/norma/llm"
	"github.com/Autumn-27/norma/permission"
	"github.com/abdelrhmansilem/virusai/db"

	"github.com/Autumn-27/norma/agentcore"
	actool "github.com/Autumn-27/norma/tool"
)

// 019 T021. The endpoint comes from configuration and the default is empty, so
// the first thing these tests pin is that nothing is sent when it is unset.
func TestWebSearchNotConfigured(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { atomic.AddInt32(&hits, 1) }))
	defer srv.Close()

	tool := webSearchTool(WebSearchConfig{}, srv.Client())
	res, err := tool.Call(context.Background(), json.RawMessage(`{"query":"acme"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError {
		t.Fatalf("an unconfigured tool must refuse, got %q", res.Flatten())
	}
	if !strings.Contains(res.Flatten(), webSearchEndpointEnv) {
		t.Fatalf("the refusal must name the variable, got %q", res.Flatten())
	}
	if n := atomic.LoadInt32(&hits); n != 0 {
		t.Fatalf("an unconfigured tool sent %d requests", n)
	}
}

func TestWebSearchSendsQueryAndKey(t *testing.T) {
	var gotQuery, gotAuth, gotAccept string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery, gotAuth, gotAccept = r.URL.Query().Get("q"), r.Header.Get("Authorization"), r.Header.Get("Accept")
		_, _ = w.Write([]byte(`{"results":[{"title":"Acme docs","url":"https://acme.example/docs","snippet":"the docs"}]}`))
	}))
	defer srv.Close()

	tool := webSearchTool(WebSearchConfig{Endpoint: srv.URL + "/search?engine=1", Key: "k-123"}, srv.Client())
	res, err := tool.Call(context.Background(), json.RawMessage(`{"query":"acme"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("configured tool refused: %q", res.Flatten())
	}
	if gotQuery != "acme" {
		t.Fatalf("query on the wire = %q", gotQuery)
	}
	if gotAuth != "Bearer k-123" {
		t.Fatalf("authorization = %q", gotAuth)
	}
	if gotAccept != "application/json" {
		t.Fatalf("accept = %q", gotAccept)
	}
	out := res.Flatten()
	if !strings.Contains(out, "Acme docs") || !strings.Contains(out, "https://acme.example/docs") {
		t.Fatalf("results missing from the output: %q", out)
	}
}

// The endpoint is configuration, so a configuration that is not an http(s) URL
// is refused rather than attempted: file:// and friends never reach a client.
func TestWebSearchRefusesNonHTTPScheme(t *testing.T) {
	for _, endpoint := range []string{"file:///etc/passwd", "ftp://example.com/search", "not a url"} {
		tool := webSearchTool(WebSearchConfig{Endpoint: endpoint}, http.DefaultClient)
		res, err := tool.Call(context.Background(), json.RawMessage(`{"query":"acme"}`), nil)
		if err != nil {
			t.Fatal(err)
		}
		if !res.IsError || !strings.Contains(res.Flatten(), "not an http(s) URL") {
			t.Fatalf("endpoint %q: got %q", endpoint, res.Flatten())
		}
	}
}

func TestWebSearchRejectsForeignShape(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body>results</body></html>`))
	}))
	defer srv.Close()

	tool := webSearchTool(WebSearchConfig{Endpoint: srv.URL}, srv.Client())
	res, err := tool.Call(context.Background(), json.RawMessage(`{"query":"acme"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError || !strings.Contains(res.Flatten(), "did not answer with") {
		t.Fatalf("an HTML answer must be refused with the expected shape named, got %q", res.Flatten())
	}
}

func TestWebSearchCapsResults(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"results":[`)
	for i := 0; i < 30; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"title":"t","url":"https://example.com/`)
		b.WriteString(string(rune('a' + i%26)))
		b.WriteString(`","snippet":"s"}`)
	}
	b.WriteString(`]}`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(b.String())) }))
	defer srv.Close()

	tool := webSearchTool(WebSearchConfig{Endpoint: srv.URL}, srv.Client())
	res, err := tool.Call(context.Background(), json.RawMessage(`{"query":"acme"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("refused: %q", res.Flatten())
	}
	if !strings.Contains(res.Flatten(), "10 more results not shown") {
		t.Fatalf("the cap is not reported: %q", res.Flatten())
	}
}

// TestWebSearchAudited is 019 T022's `TestWebSearchAudited`. The audit row is
// not a new table and not a new code path: a tool call inside a run is recorded
// by the same per-step activity capture that records every other tool
// (captureRun), so this drives a real run that calls web_search and asserts the
// row names that call.
func TestWebSearchAudited(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = w.Write([]byte(`{"results":[{"title":"Acme","url":"https://acme.example","snippet":"s"}]}`))
	}))
	defer srv.Close()

	tool := webSearchTool(WebSearchConfig{Endpoint: srv.URL}, srv.Client())
	turn := 0
	provider := captureUsageProvider{stream: func(_ context.Context, yield func(llm.StreamEvent, error) bool) {
		turn++
		events := []llm.StreamEvent{{Type: llm.SETextDelta, Text: "done"}, {Type: llm.SEMessageDelta, StopReason: "end_turn"}}
		if turn == 1 {
			events = []llm.StreamEvent{
				{Type: llm.SEToolUseStart, ToolID: "search-1", ToolName: "web_search"},
				{Type: llm.SEToolInputJSON, Text: `{"query":"acme"}`},
				{Type: llm.SEMessageDelta, StopReason: "tool_use"},
			}
		}
		for _, e := range events {
			if !yield(e, nil) {
				return
			}
		}
	}}

	var rows []db.Activity
	_, _, err := captureRun(context.Background(), agentcore.Options{
		Provider: provider, Tools: []actool.CoreTool{tool}, MaxTurns: 2,
		PermissionMode: permission.ModeBypass, WorkingDir: t.TempDir(),
	}, "search for acme", func(a db.Activity) { rows = append(rows, a) })
	if err != nil {
		t.Fatal(err)
	}
	if n := atomic.LoadInt32(&hits); n != 1 {
		t.Fatalf("the tool ran %d times, want 1", n)
	}
	var found int
	for _, a := range rows {
		if strings.Contains(a.Detail, "web_search") || strings.Contains(a.Summary, "web_search") {
			found++
		}
	}
	if found != 1 {
		t.Fatalf("activity rows naming web_search = %d, want exactly 1; rows: %+v", found, rows)
	}
}

// A valid JSON body with no results key is not an empty result set. This is the
// case a rate-limit or error envelope hits, and reporting it as "No results."
// would tell the model the search ran and found nothing.
func TestWebSearchRefusesMissingResultsKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"error":"rate limited"}`))
	}))
	defer srv.Close()

	tool := webSearchTool(WebSearchConfig{Endpoint: srv.URL}, srv.Client())
	res, err := tool.Call(context.Background(), json.RawMessage(`{"query":"acme"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError || !strings.Contains(res.Flatten(), "did not answer with") {
		t.Fatalf("a body with no results key must be refused, got %q", res.Flatten())
	}
}

// An empty list is the one shape that means "nothing found".
func TestWebSearchEmptyResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"results":[]}`))
	}))
	defer srv.Close()

	tool := webSearchTool(WebSearchConfig{Endpoint: srv.URL}, srv.Client())
	res, err := tool.Call(context.Background(), json.RawMessage(`{"query":"acme"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError || !strings.Contains(res.Flatten(), "No results.") {
		t.Fatalf("an empty list must read as no results, got %q", res.Flatten())
	}
}
