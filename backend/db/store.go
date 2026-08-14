// Package db is the data layer of the collectors' exchange.
//
// Everything that touches SQL lives here; the HTTP layer only ever sees the
// structs below. SQLite is opened in WAL mode with a busy timeout, and the
// pool is limited to a single connection - writes are serialized, which is
// plenty for this app and keeps "database is locked" from ever happening.
package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

type Store struct {
	DB *sql.DB
}

// Open opens (and creates if needed) the database at path and applies schema.sql.
func Open(path, schemaPath string) (*Store, error) {
	dsn := fmt.Sprintf(
		"file:%s?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)",
		path,
	)

	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("connecting to database: %w", err)
	}

	store := &Store{DB: sqlDB}
	if schemaPath != "" {
		if err := store.applySchema(schemaPath); err != nil {
			return nil, err
		}
	}
	return store, nil
}

func (s *Store) applySchema(schemaPath string) error {
	schema, err := os.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("reading schema: %w", err)
	}
	if _, err := s.DB.Exec(string(schema)); err != nil {
		return fmt.Errorf("applying schema: %w", err)
	}
	return nil
}

func (s *Store) Close() error {
	return s.DB.Close()
}

// ------------------------------------------------------------------ types

// User as the rest of the app sees it. Email and Phone are contact details:
// they are only ever put in a response by the trade handlers, and only for
// participants of an accepted trade.
type User struct {
	Id        int64  `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"-"`
	Phone     string `json:"-"`
	Bio       string `json:"bio"`
	CreatedAt string `json:"createdAt"`
}

// Contact is the payload unlocked by an accepted trade.
type Contact struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

func (u User) Contact() Contact {
	return Contact{Name: u.Name, Email: u.Email, Phone: u.Phone}
}

type Category struct {
	Id    int64  `json:"id"`
	Name  string `json:"name"`
	Emoji string `json:"emoji"`
}

type Item struct {
	Id          int64    `json:"id"`
	OwnerId     int64    `json:"ownerId"`
	OwnerName   string   `json:"ownerName"`
	Category    Category `json:"category"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Condition   string   `json:"condition"`
	Shelf       string   `json:"shelf"` // offer | wanted
	Traded      bool     `json:"traded"`
	Tags        []string `json:"tags"`
	CreatedAt   string   `json:"createdAt"`
	// Saved is filled in for the logged-in viewer, when asked for.
	Saved bool `json:"saved"`
}

type Trade struct {
	Id           int64    `json:"id"`
	ProposerId   int64    `json:"proposerId"`
	ProposerName string   `json:"proposerName"`
	ReceiverId   int64    `json:"receiverId"`
	ReceiverName string   `json:"receiverName"`
	OfferedItem  Item     `json:"offeredItem"`
	WantedItem   Item     `json:"wantedItem"`
	Message      string   `json:"message"`
	Status       string   `json:"status"` // pending | accepted | declined | cancelled
	CreatedAt    string   `json:"createdAt"`
	RespondedAt  string   `json:"respondedAt,omitempty"`
	// Contact is non-nil only once the trade is accepted, and only for the
	// two people involved. It holds the *other* party's details.
	Contact *Contact `json:"contact,omitempty"`
}

const (
	ShelfOffer  = "offer"
	ShelfWanted = "wanted"

	TradePending   = "pending"
	TradeAccepted  = "accepted"
	TradeDeclined  = "declined"
	TradeCancelled = "cancelled"
)

func ValidShelf(s string) bool {
	return s == ShelfOffer || s == ShelfWanted
}

func ValidCondition(c string) bool {
	switch c {
	case "mint", "good", "fair", "worn":
		return true
	}
	return false
}
