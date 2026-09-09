package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"server/db"
)

type app struct {
	store       *db.Store
	allowOrigin string
	secure      bool // set cookies as Secure (behind HTTPS in production)

	assistant  *assistant   // nil when there is no ANTHROPIC_API_KEY
	askLimiter *rateLimiter // questions cost money, so they are capped
}

const sessionCookie = "session"

// ------------------------------------------------------------------ responses

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("writing response: %v", err)
	}
}

// errorJSON keeps a single error shape so the frontend can always read .error
func errorJSON(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// ------------------------------------------------------------------ middleware

// withCORS answers preflight requests and allows the frontend origin.
//
// The original code tried to handle OPTIONS inside the POST handlers, but Go's
// router only routed POST there - preflight never reached them.
func (a *app) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", a.allowOrigin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Vary", "Origin")

		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Max-Age", "86400")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

type contextKey string

const userContextKey contextKey = "user"

// currentUser returns the logged-in user, or false when the request is anonymous.
func currentUser(r *http.Request) (db.User, bool) {
	user, ok := r.Context().Value(userContextKey).(db.User)
	return user, ok
}

// withUser resolves the session cookie and puts the user in the context.
// Anonymous requests are allowed through - handlers decide what to do.
func (a *app) withUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		user, err := a.store.UserForSession(cookie.Value)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		ctx := context.WithValue(r.Context(), userContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// requireAuth rejects anonymous requests.
//
// Every endpoint that changes anything goes through this, and takes the acting
// user from the session - never from a form field, as the old API did.
func requireAuth(handler func(http.ResponseWriter, *http.Request, db.User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := currentUser(r)
		if !ok {
			errorJSON(w, http.StatusUnauthorized, "please log in")
			return
		}
		handler(w, r, user)
	}
}

// ------------------------------------------------------------------ cookies

func (a *app) setSessionCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true, // JavaScript can't read it
		Secure:   a.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *app) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   a.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ------------------------------------------------------------------ input

// decodeJSON reads a JSON body into dst, with a sane size limit.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func trimmed(s string) string { return strings.TrimSpace(s) }
