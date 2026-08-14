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
		`INSERT INTO Session (Token, UserId, ExpiresAt) VALUES (?, ?, ?)`,
		token, userId, expires.UTC().Format(time.RFC3339),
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

	var (
		userId    int64
		expiresAt string
	)
	row := s.DB.QueryRow(`SELECT UserId, ExpiresAt FROM Session WHERE Token = ?`, token)
	if err := row.Scan(&userId, &expiresAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, err
	}

	expiry, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil || time.Now().After(expiry) {
		_ = s.DeleteSession(token)
		return User{}, ErrNotFound
	}

	return s.UserById(userId)
}

func (s *Store) DeleteSession(token string) error {
	_, err := s.DB.Exec(`DELETE FROM Session WHERE Token = ?`, token)
	return err
}

// PurgeExpiredSessions is called on startup to keep the table tidy.
func (s *Store) PurgeExpiredSessions() error {
	_, err := s.DB.Exec(`DELETE FROM Session WHERE ExpiresAt < ?`, time.Now().UTC().Format(time.RFC3339))
	return err
}
