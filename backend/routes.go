package main

import (
	"net/http"

	_ "modernc.org/sqlite"
)

func (app *app) routes() http.Handler {
	router := http.NewServeMux()

	// user authorization
	router.HandleFunc("GET /auth", app.getLogin)
	router.HandleFunc("POST /login", app.postLogin)
	router.HandleFunc("POST /register", app.postRegister)
	// item display
	router.HandleFunc("GET /user/{name}", app.getUser)
	router.HandleFunc("GET /search", app.getSearch)
	// item modification
	router.HandleFunc("POST /createItem", app.postCreateItem)
	router.HandleFunc("POST /deleteItem", app.postDeleteItem)
	router.HandleFunc("POST /addKindTag", app.postAddKindTag)
	// trading
	router.HandleFunc("POST /acceptTrade", app.acceptTradeHandler)
	router.HandleFunc("POST /addItemToTrade", app.addItemToTradeHandler)
	router.HandleFunc("GET /getTradeHistory/{name}", app.getTradeHistoryHandler)

	return router
}
