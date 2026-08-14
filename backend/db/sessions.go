package db

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"time"
)

// SessionDuration is how long a login lasts.
const SessionDuration = 7 * 24 * time.Hour

// NewSession creates a random, unguessable token for the user.
func (s *Store) NewSession(userId int64) (string, time.Time, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	expires := time.Now().Add(SessionDuration)

	_, err := s.DB.Exec(
		`INSERT INTO session (token, userid, expiresat) VALUES ($1, $2, $3)`,
		token, userId, expires.UTC(),
	)
	if err != nil {
		return "", time.Time{}, err
	}
	return token, expires, nil
}

// UserForSession resolves a token to its user, refusing expired ones.
func (s *Store) UserForSession(token string) (User, error) {
	if token == "" {
		return User{}, ErrNotFound
	}

	var userId int64
	row := s.DB.QueryRow(
		`SELECT userid FROM session WHERE token = $1 AND expiresat > now()`, token,
	)
	if err := row.Scan(&userId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, err
	}

	return s.UserById(userId)
}

func (s *Store) DeleteSession(token string) error {
	_, err := s.DB.Exec(`DELETE FROM session WHERE token = $1`, token)
	return err
}

// PurgeExpiredSessions is called on startup to keep the table tidy.
func (s *Store) PurgeExpiredSessions() error {
	_, err := s.DB.Exec(`DELETE FROM session WHERE expiresat < now()`)
	return err
}
