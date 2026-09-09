package main

import "net/http"

func (a *app) routes() http.Handler {
	mux := http.NewServeMux()

	// health
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// auth
	mux.HandleFunc("POST /api/register", a.postRegister)
	mux.HandleFunc("POST /api/login", a.postLogin)
	mux.HandleFunc("POST /api/logout", a.postLogout)
	mux.HandleFunc("GET /api/me", a.getMe)
	mux.HandleFunc("PATCH /api/me", requireAuth(a.patchProfile))

	// catalog
	mux.HandleFunc("GET /api/items", a.getItems)
	mux.HandleFunc("GET /api/items/{id}", a.getItem)
	mux.HandleFunc("POST /api/items", requireAuth(a.postItem))
	mux.HandleFunc("PATCH /api/items/{id}", requireAuth(a.patchItem))
	mux.HandleFunc("DELETE /api/items/{id}", requireAuth(a.deleteItem))
	mux.HandleFunc("GET /api/categories", a.getCategories)
	mux.HandleFunc("GET /api/sellers", a.getSellers)

	// the assistant
	mux.HandleFunc("POST /api/ask", a.postAsk)

	// saved items
	mux.HandleFunc("GET /api/saved", requireAuth(a.getSaved))
	mux.HandleFunc("PUT /api/items/{id}/saved", requireAuth(a.putSaved))
	mux.HandleFunc("DELETE /api/items/{id}/saved", requireAuth(a.deleteSaved))

	// people
	mux.HandleFunc("GET /api/users/{name}", a.getUserProfile)

	// trades
	mux.HandleFunc("GET /api/trades", requireAuth(a.getTrades))
	mux.HandleFunc("POST /api/trades", requireAuth(a.postTrade))
	mux.HandleFunc("GET /api/trades/{id}", requireAuth(a.getTrade))
	mux.HandleFunc("POST /api/trades/{id}/{action}", requireAuth(a.postTradeResponse))

	return withLogging(a.withCORS(a.withUser(mux)))
}
