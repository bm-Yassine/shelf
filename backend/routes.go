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
	router.HandleFunc("POST /addItem", app.postAddItem)
	router.HandleFunc("POST /deleteItem", app.postDeleteItem)

	return router
}
