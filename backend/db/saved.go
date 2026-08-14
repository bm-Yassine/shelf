package db

// SaveItem adds an item to the user's saved list (idempotent).
func (s *Store) SaveItem(userId, itemId int64) error {
	_, err := s.DB.Exec(
		`INSERT OR IGNORE INTO SavedItem (UserId, ItemId) VALUES (?, ?)`,
		userId, itemId,
	)
	return err
}

func (s *Store) UnsaveItem(userId, itemId int64) error {
	_, err := s.DB.Exec(
		`DELETE FROM SavedItem WHERE UserId = ? AND ItemId = ?`,
		userId, itemId,
	)
	return err
}

// SavedItems returns everything the user has saved, newest first.
func (s *Store) SavedItems(userId int64) ([]Item, error) {
	return s.Items(ItemFilter{SavedBy: userId}, userId)
}
