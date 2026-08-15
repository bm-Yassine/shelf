package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strconv"
	"testing"
	"time"

	"server/db"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func newCookieJar() (http.CookieJar, error) {
	return cookiejar.New(nil)
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

// testDatabaseURL points at a Postgres to run the suite against.
//
//	TEST_DATABASE_URL=postgres://localhost:5432/postgres?sslmode=disable go test ./...
func testDatabaseURL() string {
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		return url
	}
	return "postgres://localhost:5432/postgres?sslmode=disable"
}

// freshTestDatabase creates a throwaway database for one test and drops it
// afterwards, so tests never see each other's rows.
func freshTestDatabase(t *testing.T) *db.Store {
	t.Helper()

	// If TEST_DATABASE_URL is set, an unreachable database is a failure, not a
	// skip: otherwise the whole suite "passes" while testing nothing, which is
	// exactly how a broken run can look green.
	explicit := os.Getenv("TEST_DATABASE_URL") != ""
	unavailable := func(err error) {
		t.Helper()
		if explicit {
			t.Fatalf("cannot reach Postgres at %s: %v", testDatabaseURL(), err)
		}
		t.Skipf("no Postgres available at %s - set TEST_DATABASE_URL to run these (%v)",
			testDatabaseURL(), err)
	}

	admin, err := sql.Open("pgx", testDatabaseURL())
	if err != nil {
		unavailable(err)
	}
	if err := admin.Ping(); err != nil {
		admin.Close()
		unavailable(err)
	}
	defer admin.Close()

	name := fmt.Sprintf("shelf_test_%d_%d", time.Now().UnixNano(), os.Getpid())
	if _, err := admin.Exec(`CREATE DATABASE ` + name); err != nil {
		t.Fatalf("creating test database: %v", err)
	}

	dsn := replaceDatabase(testDatabaseURL(), name)
	store, err := db.Open(dsn, "schema.sql")
	if err != nil {
		t.Fatalf("opening test database: %v", err)
	}

	t.Cleanup(func() {
		store.Close()
		cleanup, err := sql.Open("pgx", testDatabaseURL())
		if err != nil {
			return
		}
		defer cleanup.Close()
		_, _ = cleanup.Exec(`DROP DATABASE IF EXISTS ` + name + ` WITH (FORCE)`)
	})

	return store
}

// replaceDatabase swaps the database name in a postgres:// URL.
func replaceDatabase(url, name string) string {
	slash := -1
	// find the '/' that starts the path, after "postgres://"
	for i := len("postgres://"); i < len(url); i++ {
		if url[i] == '/' {
			slash = i
			break
		}
	}
	if slash == -1 {
		return url + "/" + name
	}

	query := ""
	for i := slash; i < len(url); i++ {
		if url[i] == '?' {
			query = url[i:]
			break
		}
	}
	return url[:slash] + "/" + name + query
}
