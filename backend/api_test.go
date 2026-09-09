package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"server/db"
)

// The tests drive the real router over httptest, cookies and all - the point
// is to pin down the rules that the original API got wrong: acting as another
// user, and seeing someone's contact details without an accepted trade.

type testServer struct {
	t      *testing.T
	server *httptest.Server
	store  *db.Store
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()

	store := freshTestDatabase(t)

	application := &app{
		store:       store,
		allowOrigin: "*",
		// no assistant: the suite must not need an API key. /api/ask falls
		// back to keyword search, which is what these tests exercise.
		askLimiter: newRateLimiter(100, time.Hour),
	}
	server := httptest.NewServer(application.routes())
	t.Cleanup(server.Close)

	return &testServer{t: t, server: server, store: store}
}

// client is one logged-in (or anonymous) browser.
type client struct {
	t    *testing.T
	base string
	http *http.Client
	name string
}

func (ts *testServer) client() *client {
	ts.t.Helper()
	jar := newJar(ts.t)
	return &client{
		t:    ts.t,
		base: ts.server.URL,
		http: &http.Client{Jar: jar},
	}
}

func newJar(t *testing.T) http.CookieJar {
	t.Helper()
	jar, err := newCookieJar()
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}
	return jar
}

func (c *client) do(method, path string, body any) (*http.Response, []byte) {
	c.t.Helper()

	var reader *bytes.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			c.t.Fatalf("encoding body: %v", err)
		}
		reader = bytes.NewReader(encoded)
	} else {
		reader = bytes.NewReader(nil)
	}

	req, err := http.NewRequest(method, c.base+path, reader)
	if err != nil {
		c.t.Fatalf("building request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()

	buf := new(bytes.Buffer)
	if _, err := buf.ReadFrom(res.Body); err != nil {
		c.t.Fatalf("reading body: %v", err)
	}
	return res, buf.Bytes()
}

func (c *client) register(name string) {
	c.t.Helper()
	res, body := c.do("POST", "/api/register", map[string]string{
		"name":     name,
		"password": "password123",
		"email":    name + "@example.com",
		"phone":    "+48 600 000 000",
	})
	if res.StatusCode != http.StatusCreated {
		c.t.Fatalf("register %s: got %d - %s", name, res.StatusCode, body)
	}
	c.name = name
}

// createItem posts a listing and returns its id.
func (c *client) createItem(title string) int64 {
	c.t.Helper()
	res, body := c.do("POST", "/api/items", map[string]any{
		"categoryId":  1,
		"title":       title,
		"description": "",
		"condition":   "good",
		"shelf":       "offer",
		"tags":        []string{},
	})
	if res.StatusCode != http.StatusCreated {
		c.t.Fatalf("create item: got %d - %s", res.StatusCode, body)
	}
	var item db.Item
	if err := json.Unmarshal(body, &item); err != nil {
		c.t.Fatalf("decoding item: %v", err)
	}
	return item.Id
}

func decode[T any](t *testing.T, body []byte) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("decoding %T: %v - body was %s", out, err, body)
	}
	return out
}

// ------------------------------------------------------------------ auth

func TestRegisterAndSession(t *testing.T) {
	ts := newTestServer(t)
	alice := ts.client()

	// logged out is an answer, not an error: 200 with a null user
	res, body := alice.do("GET", "/api/me", nil)
	if res.StatusCode != http.StatusOK {
		t.Errorf("anonymous /api/me: got %d, want 200", res.StatusCode)
	}
	if anon := decode[map[string]any](t, body); anon["user"] != nil {
		t.Errorf("anonymous /api/me returned a user: %v", anon["user"])
	}

	alice.register("alice")

	res, body = alice.do("GET", "/api/me", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("/api/me after register: got %d - %s", res.StatusCode, body)
	}
	me := decode[authResponse](t, body)
	if me.User.Name != "alice" {
		t.Errorf("logged in as %q, want alice", me.User.Name)
	}

	res, _ = alice.do("POST", "/api/logout", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("logout: got %d", res.StatusCode)
	}
	res, body = alice.do("GET", "/api/me", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("/api/me after logout: got %d, want 200", res.StatusCode)
	}
	if after := decode[map[string]any](t, body); after["user"] != nil {
		t.Errorf("still logged in after logout: %v", after["user"])
	}
}

func TestPasswordHashIsNeverExposed(t *testing.T) {
	ts := newTestServer(t)
	alice := ts.client()
	alice.register("alice")

	// the old version put the bcrypt hash in a cookie and in effect used it
	// as the credential - make sure no response or cookie ever carries it
	res, body := alice.do("GET", "/api/me", nil)
	if bytes.Contains(body, []byte("$2a$")) {
		t.Error("/api/me leaked a bcrypt hash")
	}
	for _, cookie := range res.Cookies() {
		if bytes.Contains([]byte(cookie.Value), []byte("$2a$")) {
			t.Errorf("cookie %q carries a bcrypt hash", cookie.Name)
		}
	}

	res, body = alice.do("GET", "/api/users/alice", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("profile: got %d", res.StatusCode)
	}
	if bytes.Contains(body, []byte("$2a$")) || bytes.Contains(body, []byte("password")) {
		t.Errorf("public profile leaked credentials: %s", body)
	}
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	ts := newTestServer(t)
	alice := ts.client()
	alice.register("alice")

	stranger := ts.client()
	res, _ := stranger.do("POST", "/api/login", map[string]string{
		"name": "alice", "password": "wrong-password",
	})
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("login with wrong password: got %d, want 401", res.StatusCode)
	}
}

// ------------------------------------------------------------------ authorization

func TestCannotActAsAnotherUser(t *testing.T) {
	ts := newTestServer(t)

	alice := ts.client()
	alice.register("alice")
	aliceItem := alice.createItem("Alice's Dune")

	bob := ts.client()
	bob.register("bob")

	// bob tries to delete alice's item
	res, _ := bob.do("DELETE", "/api/items/"+itoa(aliceItem), nil)
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("bob deleting alice's item: got %d, want 403", res.StatusCode)
	}

	// ...and to edit it
	res, _ = bob.do("PATCH", "/api/items/"+itoa(aliceItem), map[string]any{
		"categoryId": 1, "title": "mine now", "description": "", "condition": "good",
		"shelf": "offer", "tags": []string{},
	})
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("bob editing alice's item: got %d, want 403", res.StatusCode)
	}

	// the item survived untouched
	_, body := alice.do("GET", "/api/items/"+itoa(aliceItem), nil)
	item := decode[db.Item](t, body)
	if item.Title != "Alice's Dune" || item.OwnerName != "alice" {
		t.Errorf("item was modified: %+v", item)
	}
}

func TestAnonymousCannotWrite(t *testing.T) {
	ts := newTestServer(t)
	anon := ts.client()

	for _, call := range []struct {
		method, path string
		body         any
	}{
		{"POST", "/api/items", map[string]any{"categoryId": 1, "title": "x", "description": "", "condition": "good", "shelf": "offer", "tags": []string{}}},
		{"POST", "/api/trades", map[string]any{"offeredItemId": 1, "wantedItemId": 2, "message": ""}},
		{"GET", "/api/saved", nil},
		{"GET", "/api/trades", nil},
	} {
		res, _ := anon.do(call.method, call.path, call.body)
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("anonymous %s %s: got %d, want 401", call.method, call.path, res.StatusCode)
		}
	}
}

// ------------------------------------------------------------------ trades & contacts

func setupTrade(t *testing.T, ts *testServer) (alice, bob *client, tradeId int64) {
	t.Helper()

	alice = ts.client()
	alice.register("alice")
	aliceItem := alice.createItem("Charizard")

	bob = ts.client()
	bob.register("bob")
	bobItem := bob.createItem("Game Boy")

	// bob offers his Game Boy for alice's Charizard
	res, body := bob.do("POST", "/api/trades", map[string]any{
		"offeredItemId": bobItem,
		"wantedItemId":  aliceItem,
		"message":       "fair swap?",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("proposing trade: got %d - %s", res.StatusCode, body)
	}
	trade := decode[db.Trade](t, body)
	return alice, bob, trade.Id
}

func TestContactsHiddenUntilAccepted(t *testing.T) {
	ts := newTestServer(t)
	alice, bob, tradeId := setupTrade(t, ts)

	// while pending, neither side gets contact details
	for _, c := range []*client{alice, bob} {
		_, body := c.do("GET", "/api/trades/"+itoa(tradeId), nil)
		trade := decode[db.Trade](t, body)
		if trade.Contact != nil {
			t.Errorf("%s saw contacts on a pending trade: %+v", c.name, trade.Contact)
		}
		if bytes.Contains(body, []byte("@example.com")) {
			t.Errorf("%s: pending trade response leaked an email: %s", c.name, body)
		}
	}

	// alice accepts
	res, body := alice.do("POST", "/api/trades/"+itoa(tradeId)+"/accept", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("accepting: got %d - %s", res.StatusCode, body)
	}

	// now both see the *other* person's details
	_, body = alice.do("GET", "/api/trades/"+itoa(tradeId), nil)
	trade := decode[db.Trade](t, body)
	if trade.Contact == nil {
		t.Fatal("alice got no contacts after accepting")
	}
	if trade.Contact.Name != "bob" || trade.Contact.Email != "bob@example.com" {
		t.Errorf("alice got the wrong contact: %+v", trade.Contact)
	}

	_, body = bob.do("GET", "/api/trades/"+itoa(tradeId), nil)
	trade = decode[db.Trade](t, body)
	if trade.Contact == nil || trade.Contact.Name != "alice" {
		t.Errorf("bob got the wrong contact: %+v", trade.Contact)
	}
}

func TestOutsiderCannotSeeTradeOrContacts(t *testing.T) {
	ts := newTestServer(t)
	alice, _, tradeId := setupTrade(t, ts)

	if res, _ := alice.do("POST", "/api/trades/"+itoa(tradeId)+"/accept", nil); res.StatusCode != http.StatusOK {
		t.Fatalf("accepting: got %d", res.StatusCode)
	}

	eve := ts.client()
	eve.register("eve")

	res, body := eve.do("GET", "/api/trades/"+itoa(tradeId), nil)
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("outsider reading a trade: got %d, want 404", res.StatusCode)
	}
	if bytes.Contains(body, []byte("@example.com")) {
		t.Errorf("outsider saw contact details: %s", body)
	}

	// and eve's own trade list stays empty
	_, body = eve.do("GET", "/api/trades", nil)
	trades := decode[[]db.Trade](t, body)
	if len(trades) != 0 {
		t.Errorf("outsider's trade list has %d trades", len(trades))
	}
}

func TestOnlyReceiverCanAccept(t *testing.T) {
	ts := newTestServer(t)
	_, bob, tradeId := setupTrade(t, ts)

	// bob proposed it, so bob may not accept his own proposal
	res, _ := bob.do("POST", "/api/trades/"+itoa(tradeId)+"/accept", nil)
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("proposer accepting own trade: got %d, want 403", res.StatusCode)
	}
}

func TestCannotOfferSomeoneElsesItem(t *testing.T) {
	ts := newTestServer(t)

	alice := ts.client()
	alice.register("alice")
	aliceItem := alice.createItem("Charizard")
	aliceSecond := alice.createItem("Dune")

	bob := ts.client()
	bob.register("bob")

	// bob tries to offer alice's item for alice's other item
	res, _ := bob.do("POST", "/api/trades", map[string]any{
		"offeredItemId": aliceSecond,
		"wantedItemId":  aliceItem,
		"message":       "",
	})
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("offering someone else's item: got %d, want 403", res.StatusCode)
	}
}

func TestAcceptedTradeMarksItemsAndCancelsOthers(t *testing.T) {
	ts := newTestServer(t)

	alice := ts.client()
	alice.register("alice")
	aliceItem := alice.createItem("Charizard")

	bob := ts.client()
	bob.register("bob")
	bobItem := bob.createItem("Game Boy")

	carol := ts.client()
	carol.register("carol")
	carolItem := carol.createItem("Sandman")

	// two people want alice's Charizard
	_, body := bob.do("POST", "/api/trades", map[string]any{
		"offeredItemId": bobItem, "wantedItemId": aliceItem, "message": "",
	})
	bobTrade := decode[db.Trade](t, body)

	_, body = carol.do("POST", "/api/trades", map[string]any{
		"offeredItemId": carolItem, "wantedItemId": aliceItem, "message": "",
	})
	carolTrade := decode[db.Trade](t, body)

	// alice accepts bob's
	if res, _ := alice.do("POST", "/api/trades/"+itoa(bobTrade.Id)+"/accept", nil); res.StatusCode != http.StatusOK {
		t.Fatalf("accepting bob's trade failed")
	}

	// carol's proposal is now moot
	_, body = carol.do("GET", "/api/trades/"+itoa(carolTrade.Id), nil)
	trade := decode[db.Trade](t, body)
	if trade.Status != db.TradeCancelled {
		t.Errorf("competing trade status is %q, want cancelled", trade.Status)
	}

	// the traded items are flagged
	_, body = alice.do("GET", "/api/items/"+itoa(aliceItem), nil)
	if item := decode[db.Item](t, body); !item.Traded {
		t.Error("accepted item is not marked as traded")
	}
}

func TestCannotAnswerTwice(t *testing.T) {
	ts := newTestServer(t)
	alice, _, tradeId := setupTrade(t, ts)

	if res, _ := alice.do("POST", "/api/trades/"+itoa(tradeId)+"/decline", nil); res.StatusCode != http.StatusOK {
		t.Fatal("declining failed")
	}
	res, _ := alice.do("POST", "/api/trades/"+itoa(tradeId)+"/accept", nil)
	if res.StatusCode != http.StatusConflict {
		t.Errorf("answering twice: got %d, want 409", res.StatusCode)
	}
}

// ------------------------------------------------------------------ browse

func TestFilters(t *testing.T) {
	ts := newTestServer(t)

	alice := ts.client()
	alice.register("alice")
	alice.createItem("Dune paperback")

	bob := ts.client()
	bob.register("bob")
	bob.createItem("Game Boy Color")
	// bob also wants something
	res, _ := bob.do("POST", "/api/items", map[string]any{
		"categoryId": 2, "title": "Charizard wanted", "description": "",
		"condition": "good", "shelf": "wanted", "tags": []string{"pokemon"},
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatal("creating wanted item failed")
	}

	cases := []struct {
		name  string
		query string
		want  int
	}{
		{"everything", "", 3},
		{"by text", "?q=dune", 1},
		{"by seller", "?seller=bob", 2},
		{"by shelf", "?shelf=wanted", 1},
		{"by category", "?category=2", 1},
		{"by tag", "?tag=pokemon", 1},
		{"seller and shelf", "?seller=bob&shelf=offer", 1},
		{"no match", "?q=nothing-like-this", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, body := alice.do("GET", "/api/items"+tc.query, nil)
			items := decode[[]db.Item](t, body)
			if len(items) != tc.want {
				t.Errorf("query %q returned %d items, want %d", tc.query, len(items), tc.want)
			}
		})
	}

	// "others=true" hides your own shelf
	_, body := alice.do("GET", "/api/items?others=true", nil)
	items := decode[[]db.Item](t, body)
	for _, item := range items {
		if item.OwnerName == "alice" {
			t.Errorf("others=true returned alice's own item %q", item.Title)
		}
	}
}

func TestSavedItems(t *testing.T) {
	ts := newTestServer(t)

	alice := ts.client()
	alice.register("alice")
	aliceItem := alice.createItem("Dune")

	bob := ts.client()
	bob.register("bob")

	if res, _ := bob.do("PUT", "/api/items/"+itoa(aliceItem)+"/saved", nil); res.StatusCode != http.StatusOK {
		t.Fatal("saving failed")
	}

	_, body := bob.do("GET", "/api/saved", nil)
	saved := decode[[]db.Item](t, body)
	if len(saved) != 1 || saved[0].Id != aliceItem {
		t.Fatalf("saved list is %+v", saved)
	}
	if !saved[0].Saved {
		t.Error("saved item is not flagged as saved")
	}

	// alice's own view of the item is not affected by bob's save
	_, body = alice.do("GET", "/api/items/"+itoa(aliceItem), nil)
	if item := decode[db.Item](t, body); item.Saved {
		t.Error("alice's item shows as saved for alice")
	}

	// unsaving
	if res, _ := bob.do("DELETE", "/api/items/"+itoa(aliceItem)+"/saved", nil); res.StatusCode != http.StatusOK {
		t.Fatal("unsaving failed")
	}
	_, body = bob.do("GET", "/api/saved", nil)
	if saved := decode[[]db.Item](t, body); len(saved) != 0 {
		t.Errorf("saved list still has %d items", len(saved))
	}
}

func TestValidation(t *testing.T) {
	ts := newTestServer(t)
	alice := ts.client()
	alice.register("alice")

	cases := []struct {
		name string
		body map[string]any
	}{
		{"no title", map[string]any{"categoryId": 1, "title": "  ", "description": "", "condition": "good", "shelf": "offer", "tags": []string{}}},
		{"no category", map[string]any{"categoryId": 0, "title": "x", "description": "", "condition": "good", "shelf": "offer", "tags": []string{}}},
		{"bad shelf", map[string]any{"categoryId": 1, "title": "x", "description": "", "condition": "good", "shelf": "nonsense", "tags": []string{}}},
		{"bad condition", map[string]any{"categoryId": 1, "title": "x", "description": "", "condition": "perfect", "shelf": "offer", "tags": []string{}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, _ := alice.do("POST", "/api/items", tc.body)
			if res.StatusCode != http.StatusBadRequest {
				t.Errorf("got %d, want 400", res.StatusCode)
			}
		})
	}

	// registration rules
	for _, tc := range []struct {
		name string
		body map[string]string
	}{
		{"short name", map[string]string{"name": "ab", "password": "password123", "email": "a@b.com"}},
		{"short password", map[string]string{"name": "someone", "password": "short", "email": "a@b.com"}},
		{"no email", map[string]string{"name": "someone", "password": "password123", "email": ""}},
		{"bad email", map[string]string{"name": "someone", "password": "password123", "email": "not-an-email"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, _ := ts.client().do("POST", "/api/register", tc.body)
			if res.StatusCode != http.StatusBadRequest {
				t.Errorf("got %d, want 400", res.StatusCode)
			}
		})
	}

	// duplicate username
	other := ts.client()
	res, _ := other.do("POST", "/api/register", map[string]string{
		"name": "alice", "password": "password123", "email": "a@b.com",
	})
	if res.StatusCode != http.StatusConflict {
		t.Errorf("duplicate username: got %d, want 409", res.StatusCode)
	}
}
