package database

import (
	"database/sql"
	"fmt"
)

type User struct {
	Id       int64
	UserName string
	Password string
}

func QueryUsers(db *sql.DB) ([]User, error) {
	var users []User

	rows, err := db.Query("SELECT * FROM users;")
	if err != nil {
		return nil, fmt.Errorf("error with query: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var user User
		if err := rows.Scan(&user.Id, &user.UserName, &user.Password); err != nil {
			return nil, fmt.Errorf("error while scanning: %v", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during iteration: %v", err)
	}

	return users, nil
}

// Queries the database for a user with the given username and password.
//
// Returns the user if found, [sql.ErrNoRows] otherwise.
func QueryUserByUserNameAndPassword(db *sql.DB, userName string, password string) (User, error) {
	var user User

	row := db.QueryRow("SELECT * FROM users WHERE UserName = ? AND Password = ?", userName, password)
	if err := row.Scan(&user.Id, &user.UserName, &user.Password); err != nil {
		if err == sql.ErrNoRows {
			return user, fmt.Errorf("no user with username: '%v' and password: '%v'", userName, password)
		}
		return user, fmt.Errorf("error while scanning: %v", err)
	}

	return user, nil
}

// Adds a new user with the specified username and password to the database.
//
// Returns the id of the newly added user if successful,
// or an error when there already is a user with the given username in the database.
func AddUser(db *sql.DB, userName string, password string) (int64, error) {
	result, err := db.Exec("INSERT INTO users (UserName, Password) VALUES (?, ?)", userName, password)
	if err != nil {
		return 0, fmt.Errorf("error while inserting: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("error with last index: %v", err)
	}

	return id, nil
}

func GetUserHash(db *sql.DB, userName string) (string, error) {
	var passwordHash string
	query := "SELECT Password FROM users WHERE UserName = ?"

	row := db.QueryRow(query, userName)
	if err := row.Scan(&passwordHash); err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("no user with username: '%v'", userName)
		}
		return "", fmt.Errorf("error while scanning: %v", err)
	}

	return passwordHash, nil
}
