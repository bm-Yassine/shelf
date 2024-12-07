package database

import (
	"database/sql"
	"fmt"

	"example.com/database/user"
)

func QueryUsers(db *sql.DB) ([]user.User, error) {
	var users []user.User

	rows, err := db.Query("SELECT * FROM users;")
	if err != nil {
		return nil, fmt.Errorf("error with query: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var user user.User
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

func QueryUserByUserNameAndPassword(db *sql.DB, userName string, password string) (user.User, error) {
	var user user.User

	row := db.QueryRow("SELECT * FROM users WHERE UserName = ? AND Password = ?", userName, password)
	if err := row.Scan(&user.Id, &user.UserName, &user.Password); err != nil {
		if err == sql.ErrNoRows {
			return user, fmt.Errorf("no user with username: '%v' and password: '%v'", userName, password)
		}
		return user, fmt.Errorf("error while scanning: %v", err)
	}

	return user, nil
}

func AddUserRaw(db *sql.DB, userName string, password string) (int64, error) {
	user := user.User{UserName: userName, Password: password}
	return addUser(db, user)
}

func addUser(db *sql.DB, user user.User) (int64, error) {
	result, err := db.Exec("INSERT INTO users (UserName, Password) VALUES (?, ?)", user.UserName, user.Password)
	if err != nil {
		return 0, fmt.Errorf("error while inserting: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("error with last index: %v", err)
	}

	return id, nil
}
