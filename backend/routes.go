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
	router.HandleFunc("POST /beginTrade", app.postBeginTrade)
	router.HandleFunc("POST /acceptTrade", app.postAcceptTrade)
	router.HandleFunc("POST /unacceptTrade", app.postUnacceptTrade)
	router.HandleFunc("POST /addItemToTrade", app.postAddItemToTrade)
	router.HandleFunc("POST /removeItemFromTrade", app.postRemoveItemFromTrade)
	router.HandleFunc("GET /tradeHistory/{name}", app.getTradeHistory)
	router.HandleFunc("GET /trade/{id}", app.getTrade)

	return router
}
