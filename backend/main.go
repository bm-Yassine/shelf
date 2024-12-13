package main

import (
	"log"
	"net/http"

	"database/sql"

	_ "modernc.org/sqlite"
)

type app struct {
	DB *sql.DB
}

func main() {
	db, err := sql.Open("sqlite", `item_exchange.db`)
	if err != nil {
		log.Fatalf("error opening DB: %v\n", err)
	}

	app := app{
		DB: db,
	}

	server := http.Server{
		Addr:    ":8080",
		Handler: app.routes(),
	}

	log.Println("Server started on port :8080")
	server.ListenAndServe()
}
