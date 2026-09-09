package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"server/db"
)

const (
	maxQuestionLength = 300
	askTimeout        = 45 * time.Second
)

// postAsk answers a question in plain language about what is on the site.
//
// With an ANTHROPIC_API_KEY set it goes through Claude; without one - or if the
// API call fails - it falls back to picking the longest words out of the
// question and searching for those, and says so in the response, so the page
// works either way.
func (a *app) postAsk(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Question string `json:"question"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		errorJSON(w, http.StatusBadRequest, "expected a question")
		return
	}

	question := trimmed(body.Question)
	if question == "" {
		errorJSON(w, http.StatusBadRequest, "type a question first")
		return
	}
	if len([]rune(question)) > maxQuestionLength {
		errorJSON(w, http.StatusBadRequest, "that question is too long, keep it under 300 characters")
		return
	}

	var viewerId int64
	if user, ok := currentUser(r); ok {
		viewerId = user.Id
	}

	if !a.askLimiter.allow(askKey(r, viewerId)) {
		errorJSON(w, http.StatusTooManyRequests, "that's a lot of questions - give it a few minutes")
		return
	}

	if a.assistant != nil {
		ctx, cancel := context.WithTimeout(r.Context(), askTimeout)
		defer cancel()

		result, err := a.assistant.ask(ctx, question, viewerId)
		if err == nil {
			writeJSON(w, http.StatusOK, result)
			return
		}
		// a missing key, a rate limit at the API, a timeout: still answer
		log.Printf("assistant unavailable, falling back to keywords: %v", err)
	}

	result, err := a.keywordAnswer(question, viewerId)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not search the listings")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// askKey rate-limits per account when logged in, per IP otherwise.
func askKey(r *http.Request, viewerId int64) string {
	if viewerId > 0 {
		return "user:" + strconv.FormatInt(viewerId, 10)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	// behind Render/Vercel the real client address is in this header
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		host = strings.TrimSpace(strings.Split(forwarded, ",")[0])
	}
	return "ip:" + host
}

// keywordAnswer is the no-API-key path: search for the most distinctive words
// in the question and let the cards speak for themselves.
func (a *app) keywordAnswer(question string, viewerId int64) (askResult, error) {
	result := askResult{Source: "keywords", Items: []db.Item{}, Collectors: []db.Collector{}}

	seen := map[int64]bool{}
	for _, word := range keywords(question, 3) {
		filter := db.ItemFilter{Query: word, Limit: maxToolItems}
		items, err := a.store.Items(filter, viewerId)
		if err != nil {
			return askResult{}, err
		}
		for _, item := range items {
			if seen[item.Id] || len(result.Items) >= maxToolItems {
				continue
			}
			seen[item.Id] = true
			result.Items = append(result.Items, item)
		}
		if result.Interpreted.Query == "" && len(items) > 0 {
			result.Interpreted.Query = word
		}
	}

	if result.Interpreted.Query != "" {
		collectors, err := a.store.KnowledgeableCollectors(
			db.ItemFilter{Query: result.Interpreted.Query}, 4)
		if err != nil {
			return askResult{}, err
		}
		result.Collectors = collectors
	}
	return result, nil
}

// stopWords are the words that would match half the catalog.
var stopWords = map[string]bool{
	"the": true, "and": true, "for": true, "with": true, "who": true, "what": true,
	"where": true, "which": true, "have": true, "has": true, "any": true, "some": true,
	"looking": true, "want": true, "wants": true, "wanted": true, "someone": true,
	"anyone": true, "does": true, "know": true, "knows": true, "about": true,
	"that": true, "this": true, "there": true, "would": true, "could": true,
	"good": true, "best": true, "can": true, "you": true, "get": true, "his": true,
	"her": true, "their": true, "trade": true, "swap": true, "shelf": true,
	"item": true, "items": true, "collector": true, "collectors": true,
}

// keywords picks the longest non-obvious words out of a question.
func keywords(question string, limit int) []string {
	cleaned := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return ' '
	}, question)

	words := []string{}
	for _, word := range strings.Fields(strings.ToLower(cleaned)) {
		if len(word) < 4 || stopWords[word] {
			continue
		}
		words = append(words, word)
	}

	// longest first: "charizard" tells us more than "cards"
	for i := 1; i < len(words); i++ {
		for j := i; j > 0 && len(words[j]) > len(words[j-1]); j-- {
			words[j], words[j-1] = words[j-1], words[j]
		}
	}
	if len(words) > limit {
		words = words[:limit]
	}
	return words
}
