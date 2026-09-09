package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"server/db"
)

// The assistant itself needs an API key, so these tests cover everything
// around it: the keyword fallback that runs without one, the limits on the
// endpoint, and - the one that matters - that nothing private ever reaches
// the model.

func TestAskFallsBackToKeywordSearch(t *testing.T) {
	ts := newTestServer(t)

	mara := ts.client()
	mara.register("mara")
	mara.createItem("Dune first edition")

	asker := ts.client()
	res, body := asker.do("POST", "/api/ask", map[string]string{
		"question": "does anyone have a first edition of Dune?",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("ask: got %d - %s", res.StatusCode, body)
	}

	answer := decode[askResult](t, body)
	if answer.Source != "keywords" {
		t.Errorf("source = %q, want keywords when there is no API key", answer.Source)
	}
	if len(answer.Items) != 1 || answer.Items[0].Title != "Dune first edition" {
		t.Fatalf("expected to find Mara's listing, got %+v", answer.Items)
	}
	if len(answer.Collectors) == 0 || answer.Collectors[0].Name != "mara" {
		t.Errorf("expected mara as the collector to ask, got %+v", answer.Collectors)
	}
}

func TestAskValidatesTheQuestion(t *testing.T) {
	ts := newTestServer(t)
	asker := ts.client()

	if res, _ := asker.do("POST", "/api/ask", map[string]string{"question": "   "}); res.StatusCode != http.StatusBadRequest {
		t.Errorf("empty question: got %d, want 400", res.StatusCode)
	}

	long := strings.Repeat("vinyl ", 100)
	if res, _ := asker.do("POST", "/api/ask", map[string]string{"question": long}); res.StatusCode != http.StatusBadRequest {
		t.Errorf("overlong question: got %d, want 400", res.StatusCode)
	}
}

func TestAskIsRateLimited(t *testing.T) {
	store := freshTestDatabase(t)
	application := &app{store: store, allowOrigin: "*", askLimiter: newRateLimiter(2, time.Hour)}
	server := httptest.NewServer(application.routes())
	t.Cleanup(server.Close)

	asker := &client{t: t, base: server.URL, http: &http.Client{Jar: newJar(t)}}

	for i := 0; i < 2; i++ {
		if res, body := asker.do("POST", "/api/ask", map[string]string{"question": "any vinyl?"}); res.StatusCode != http.StatusOK {
			t.Fatalf("question %d: got %d - %s", i+1, res.StatusCode, body)
		}
	}
	if res, _ := asker.do("POST", "/api/ask", map[string]string{"question": "any vinyl?"}); res.StatusCode != http.StatusTooManyRequests {
		t.Errorf("third question: got %d, want 429", res.StatusCode)
	}
}

// What we send Claude is public listing data. Emails and phone numbers are
// only ever released through an accepted trade, and they must not leak into a
// prompt either.
func TestNothingPrivateReachesTheModel(t *testing.T) {
	ts := newTestServer(t)

	mara := ts.client()
	mara.register("mara")
	mara.createItem("Blue Note pressing")

	items, err := ts.store.Items(db.ItemFilter{}, 0)
	if err != nil {
		t.Fatalf("loading items: %v", err)
	}
	payload := describeItems(items)

	for _, secret := range []string{"mara@example.com", "+48 600 000 000", "password123"} {
		if strings.Contains(payload, secret) {
			t.Errorf("payload sent to the model contains %q:\n%s", secret, payload)
		}
	}
	if !strings.Contains(payload, "Blue Note pressing") {
		t.Errorf("payload should contain the listing itself:\n%s", payload)
	}
}

func TestCollectorRankingPrefersTheDeeperShelf(t *testing.T) {
	ts := newTestServer(t)

	mara := ts.client()
	mara.register("mara")
	mara.createItem("Vinyl - Kind of Blue")
	mara.createItem("Vinyl - A Love Supreme")
	mara.createItem("Vinyl - Blue Train")

	tom := ts.client()
	tom.register("tom")
	tom.createItem("Vinyl - Rumours")

	collectors, err := ts.store.KnowledgeableCollectors(db.ItemFilter{Query: "vinyl"}, 5)
	if err != nil {
		t.Fatalf("ranking: %v", err)
	}
	if len(collectors) != 2 {
		t.Fatalf("expected both collectors, got %+v", collectors)
	}
	if collectors[0].Name != "mara" || collectors[0].Matches != 3 {
		t.Errorf("expected mara first with 3 matches, got %+v", collectors[0])
	}
	if len(collectors[0].Samples) != 3 {
		t.Errorf("expected up to 3 sample titles, got %v", collectors[0].Samples)
	}
}

func TestKeywordsPicksTheDistinctiveWords(t *testing.T) {
	got := keywords("does anyone have a Charizard card they would trade?", 3)
	if len(got) == 0 || got[0] != "charizard" {
		t.Fatalf("expected charizard first, got %v", got)
	}
	for _, word := range got {
		if stopWords[word] {
			t.Errorf("%q is a stop word and should have been dropped", word)
		}
	}
}
