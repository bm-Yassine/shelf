package main

import (
	"net/http"

	_ "modernc.org/sqlite"
)

func (app *app) routes() http.Handler {
	router := http.NewServeMux()
	router.HandleFunc("POST /login", app.postLogin)
	router.HandleFunc("POST /register", app.postRegister)
	router.HandleFunc("GET /auth", app.getLogin)
	router.HandleFunc("GET /user/{name}", app.getUser)
	router.HandleFunc("GET /search", app.getSearch)








	
	router.HandleFunc("POST /acceptTrade", app.acceptTradeHandler)
	router.HandleFunc("POST /addItemToTrade", app.addItemToTradeHandler)
	router.HandleFunc("POST /createItem", app.createItemHandler)
	router.HandleFunc("POST /removeItem", app.removeItemHandler)
	router.HandleFunc("GET /getTradeHistory/{name}", app.getTradeHistoryHandler)

	return router
}
