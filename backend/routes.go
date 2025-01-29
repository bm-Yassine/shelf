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
	router.HandleFunc("/acceptTrade", app.acceptTradeHandler)
	router.HandleFunc("/addItemToTrade", app.addItemToTradeHandler)
	router.HandleFunc("/createItem", app.createItemHandler)
	router.HandleFunc("/removeItem", app.removeItemHandler)
	router.HandleFunc("/getTradeHistory", app.getTradeHistoryHandler)

	return router
}
