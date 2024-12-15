package database

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

const DB_PATH string = `../test.db`

// helper function to reduce duplication
func openTestDB() *sql.DB {
	db, _ := sql.Open("sqlite", DB_PATH)
	return db
}

func TestOpenDB(t *testing.T) {
	_, err := sql.Open("sqlite", DB_PATH)
	if err != nil {
		t.Fatalf("error opening DB: %v\n", err)
	}
}

func TestQueryUsers(t *testing.T) {
	db := openTestDB()

	users, err := QueryUsers(db)
	if err != nil {
		t.Fatalf("error in QueryUsers: %v", err)
	}

	expectedNames := []string{
		"Pararos",
		"JackobeN",
		"TheRetard",
		"Robson",
		"Kao",
		"wicio2002",
		"Yassine",
		"test",
	}

	if len(expectedNames) != len(users) {
		t.Fatalf("Expected %v users, got %v", len(expectedNames), len(users))
	}

	for i := range expectedNames {
		expectedName := expectedNames[i]
		user := users[i]
		if expectedName != user.Name {
			t.Fatalf("User %v was expected to be '%v', got '%v'", i, expectedName, user.Name)
		}
	}
}
