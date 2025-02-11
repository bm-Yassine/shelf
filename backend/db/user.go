package database

import (
	"database/sql"
	"fmt"
)

// A user. Has the same representation as in the database.
type User struct {
	Id       int64
	Name     string
	Password string
}

func GetUsers(db *sql.DB) ([]User, error) {
	users := []User{}

	rows, err := db.Query(`SELECT * FROM User;`)
	if err != nil {
		return nil, fmt.Errorf("error with query: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var user User
		if err := rows.Scan(&user.Id, &user.Name, &user.Password); err != nil {
			return nil, fmt.Errorf("error while scanning: %v", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during iteration: %v", err)
	}

	return users, nil
}

// Gets the user with the given username.
//
// Returns the user if found, [sql.ErrNoRows] otherwise.
func GetUserByName(db *sql.DB, userName string) (User, error) {
	var user User

	row := db.QueryRow(`SELECT * FROM User WHERE Name = ?`, userName)
	if err := row.Scan(&user.Id, &user.Name, &user.Password); err != nil {
		if err == sql.ErrNoRows {
			return user, fmt.Errorf("no user with username: '%v'", userName)
		}
		return user, fmt.Errorf("error while scanning: %v", err)
	}

	return user, nil
}

// Gets the user with the given username and password.
//
// Returns the user if found, [sql.ErrNoRows] otherwise.
func GetUserByNameAndPassword(db *sql.DB, userName string, password string) (User, error) {
	var user User

	row := db.QueryRow(`SELECT * FROM User WHERE Name = ? AND Password = ?`, userName, password)
	if err := row.Scan(&user.Id, &user.Name, &user.Password); err != nil {
		if err == sql.ErrNoRows {
			return user, fmt.Errorf("no user with username: '%v' and password: '%v'", userName, password)
		}
		return user, fmt.Errorf("error while scanning: %v", err)
	}

	return user, nil
}

func GetUserHash(db *sql.DB, userName string) (string, error) {
	var passwordHash string
	query := `SELECT Password FROM User WHERE Name = ?`

	row := db.QueryRow(query, userName)
	if err := row.Scan(&passwordHash); err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("no user with username: '%v'", userName)
		}
		return "", fmt.Errorf("error while scanning: %v", err)
	}

	return passwordHash, nil
}

// Adds a new user with the specified username and password.
//
// Returns the id of the newly added user if successful,
// or an error when there already is a user with the given username in the database.
func AddUser(db *sql.DB, userName string, password string) (int64, error) {
	result, err := db.Exec(`INSERT INTO User (Name, Password) VALUES (?, ?)`, userName, password)
	if err != nil {
		return 0, fmt.Errorf("error while inserting: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("error with last index: %v", err)
	}

	return id, nil
}
