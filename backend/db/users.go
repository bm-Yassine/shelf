package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrNameTaken      = errors.New("username already taken")
	ErrBadCredentials = errors.New("wrong username or password")
)

const userColumns = `userid, name, email, phone, bio, to_char(createdat, ` + tsFormat + `)`

func scanUser(row interface{ Scan(...any) error }) (User, error) {
	var u User
	err := row.Scan(&u.Id, &u.Name, &u.Email, &u.Phone, &u.Bio, &u.CreatedAt)
	return u, err
}

// CreateUser hashes the password and stores the new account.
func (s *Store) CreateUser(name, password, email, phone string) (User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, fmt.Errorf("hashing password: %w", err)
	}

	var id int64
	err = s.DB.QueryRow(
		`INSERT INTO "user" (name, password, email, phone) VALUES ($1, $2, $3, $4) RETURNING userid`,
		name, string(hash), email, phone,
	).Scan(&id)
	if err != nil {
		// unique index on lower(name)
		if strings.Contains(err.Error(), "idx_user_name_lower") || strings.Contains(err.Error(), "duplicate key") {
			return User{}, ErrNameTaken
		}
		return User{}, fmt.Errorf("inserting user: %w", err)
	}

	return s.UserById(id)
}

// Authenticate checks the password against the stored bcrypt hash.
//
// The hash never leaves this function - the old version handed it to the
// browser as a cookie, which meant anyone holding a hash could log in.
func (s *Store) Authenticate(name, password string) (User, error) {
	var (
		id   int64
		hash string
	)
	row := s.DB.QueryRow(`SELECT userid, password FROM "user" WHERE lower(name) = lower($1)`, name)
	if err := row.Scan(&id, &hash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// same error either way, so we don't leak which usernames exist
			return User{}, ErrBadCredentials
		}
		return User{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return User{}, ErrBadCredentials
	}
	return s.UserById(id)
}

func (s *Store) UserById(id int64) (User, error) {
	row := s.DB.QueryRow(`SELECT `+userColumns+` FROM "user" WHERE userid = $1`, id)
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (s *Store) UserByName(name string) (User, error) {
	row := s.DB.QueryRow(`SELECT `+userColumns+` FROM "user" WHERE lower(name) = lower($1)`, name)
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

// UpdateProfile changes the details a user is allowed to edit.
func (s *Store) UpdateProfile(userId int64, email, phone, bio string) (User, error) {
	_, err := s.DB.Exec(
		`UPDATE "user" SET email = $1, phone = $2, bio = $3 WHERE userid = $4`,
		email, phone, bio, userId,
	)
	if err != nil {
		return User{}, err
	}
	return s.UserById(userId)
}
