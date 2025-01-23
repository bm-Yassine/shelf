package database

import (
	"database/sql"
)

type Trade struct {
	User1         User
	User2         User
	User1Items    []Item
	User2Items    []Item
	User1Accepted bool
	User2Accepted bool
}

// Adds a new trade into the database.
//
// Doesn't check if the item ids actually belong to the users.
func StartNewTrade(
	db *sql.DB,
	user1Id int64,
	user2Id int64,
	user1ItemIds []int64,
	user2ItemIds []int64,
) error {
	newTradeCommand := `INSERT INTO Trade (User1Id, User2Id, User1Accepted, User2Accepted) VALUES (?, ?, 0, 0);`

	result, err := db.Exec(newTradeCommand, user1Id, user2Id)
	if err != nil {
		return err
	}

	newTradeId, err := result.LastInsertId()
	if err != nil {
		return err
	}

	addItemToTradeCommand := `UPDATE Item SET TradeId = ? WHERE ItemId = ?;`

	for _, itemId := range user1ItemIds {
		_, err := db.Exec(addItemToTradeCommand, newTradeId, itemId)
		if err != nil {
			return err
		}
	}
	for _, itemId := range user2ItemIds {
		_, err := db.Exec(addItemToTradeCommand, newTradeId, itemId)
		if err != nil {
			return err
		}
	}

	return nil
}
