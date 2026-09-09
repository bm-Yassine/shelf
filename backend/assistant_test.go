package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// A stand-in for the Messages API, so the loop can be tested without a key and
// without spending anything: the first reply asks for a search, the second
// answers. It records what was sent, which is how we check that only public
// listing data goes out.
type fakeClaude struct {
	requests []map[string]any
	replies  []string
}

func (f *fakeClaude) start(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var parsed map[string]any
		if err := json.Unmarshal(body, &parsed); err != nil {
			t.Errorf("request was not JSON: %v", err)
		}
		f.requests = append(f.requests, parsed)

		if len(f.requests) > len(f.replies) {
			t.Errorf("the loop made %d calls, only %d were staged", len(f.requests), len(f.replies))
			http.Error(w, "unexpected call", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, f.replies[len(f.requests)-1])
	}))
	t.Cleanup(server.Close)
	return server
}

const toolUseReply = `{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5",
 "content":[{"type":"tool_use","id":"toolu_1","name":"search_listings","input":{"query":"dune"}}],
 "stop_reason":"tool_use","usage":{"input_tokens":10,"output_tokens":5}}`

const answerReply = `{"id":"msg_2","type":"message","role":"assistant","model":"claude-opus-5",
 "content":[{"type":"text","text":"Mara has a first edition of Dune on her shelf."}],
 "stop_reason":"end_turn","usage":{"input_tokens":20,"output_tokens":15}}`

func TestAssistantSearchesThenAnswers(t *testing.T) {
	ts := newTestServer(t)

	mara := ts.client()
	mara.register("mara")
	mara.createItem("Dune first edition")

	fake := &fakeClaude{replies: []string{toolUseReply, answerReply}}
	server := fake.start(t)

	subject := &assistant{
		client: anthropic.NewClient(option.WithAPIKey("test-key"), option.WithBaseURL(server.URL)),
		model:  "claude-opus-5",
		store:  ts.store,
	}

	result, err := subject.ask(context.Background(), "who has a first edition of Dune?", 0)
	if err != nil {
		t.Fatalf("ask: %v", err)
	}

	if result.Source != "claude" {
		t.Errorf("source = %q, want claude", result.Source)
	}
	if !strings.Contains(result.Answer, "first edition of Dune") {
		t.Errorf("answer = %q", result.Answer)
	}
	if len(result.Items) != 1 || result.Items[0].Title != "Dune first edition" {
		t.Fatalf("expected the listing the tool found, got %+v", result.Items)
	}
	if result.Interpreted.Query != "dune" {
		t.Errorf("interpreted query = %q, want dune", result.Interpreted.Query)
	}
	if len(result.Collectors) == 0 || result.Collectors[0].Name != "mara" {
		t.Errorf("expected mara among the collectors, got %+v", result.Collectors)
	}

	if len(fake.requests) != 2 {
		t.Fatalf("expected a search call and an answer call, got %d", len(fake.requests))
	}

	// the tool is offered, and the question is the only thing in the first turn
	tools, _ := json.Marshal(fake.requests[0]["tools"])
	if !strings.Contains(string(tools), "search_listings") {
		t.Errorf("first call did not offer the tool: %s", tools)
	}

	// the second call carries the rows we found - and nothing private
	second, _ := json.Marshal(fake.requests[1])
	if !strings.Contains(string(second), "Dune first edition") {
		t.Errorf("tool result did not reach the model: %s", second)
	}
	for _, secret := range []string{"mara@example.com", "+48 600 000 000"} {
		if strings.Contains(string(second), secret) {
			t.Errorf("sent %q to the model:\n%s", secret, second)
		}
	}
}

// A question that finds nothing should still come back as an answer, not an error.
func TestAssistantHandlesNoMatches(t *testing.T) {
	ts := newTestServer(t)

	fake := &fakeClaude{replies: []string{toolUseReply,
		`{"id":"msg_2","type":"message","role":"assistant","model":"claude-opus-5",
		  "content":[{"type":"text","text":"Nothing on the site matches that right now."}],
		  "stop_reason":"end_turn","usage":{"input_tokens":20,"output_tokens":10}}`}}
	server := fake.start(t)

	subject := &assistant{
		client: anthropic.NewClient(option.WithAPIKey("test-key"), option.WithBaseURL(server.URL)),
		model:  "claude-opus-5",
		store:  ts.store,
	}

	result, err := subject.ask(context.Background(), "anyone got a moon rock?", 0)
	if err != nil {
		t.Fatalf("ask: %v", err)
	}
	if len(result.Items) != 0 || len(result.Collectors) != 0 {
		t.Errorf("expected nothing found, got %+v / %+v", result.Items, result.Collectors)
	}
	if !strings.Contains(result.Answer, "Nothing on the site") {
		t.Errorf("answer = %q", result.Answer)
	}
}
