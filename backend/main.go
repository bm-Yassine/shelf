// Command server is the API behind the collectors' exchange.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"server/db"
)

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func main() {
	var (
		port        = env("PORT", "8080")
		dbPath      = env("DB_PATH", "exchange.db")
		schemaPath  = env("SCHEMA_PATH", "schema.sql")
		allowOrigin = env("ALLOW_ORIGIN", "http://localhost:3000")
		secure      = os.Getenv("SECURE_COOKIES") == "true"
	)

	store, err := db.Open(dbPath, schemaPath)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer store.Close()

	if err := store.PurgeExpiredSessions(); err != nil {
		log.Printf("could not purge old sessions: %v", err)
	}

	if os.Getenv("SEED") == "true" {
		if err := seed(store); err != nil {
			log.Fatalf("seeding: %v", err)
		}
		log.Println("seeded demo data")
	}

	application := &app{store: store, allowOrigin: allowOrigin, secure: secure}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           application.routes(),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	log.Printf("collectors' exchange API on http://localhost:%s (allowing %s)", port, allowOrigin)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}
