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

	for _, itemId := range user1ItemIds {
		err := AddItemToTrade(db, newTradeId, itemId)
		if err != nil {
			return err
		}
	}
	for _, itemId := range user2ItemIds {
		err := AddItemToTrade(db, newTradeId, itemId)
		if err != nil {
			return err
		}
	}

	return nil
}

// Adds an item to a trade.
func AddItemToTrade(db *sql.DB, itemId int64, tradeId int64) error {
	addItemToTradeCommand := `UPDATE Item SET TradeId = ? WHERE ItemId = ?;`

	_, err := db.Exec(addItemToTradeCommand, tradeId, itemId)

	return err
}

// Removes an item from the trade it's in.
//
// If the item is not in a trade, this does nothing.
func RemoveItemFromTrade(db *sql.DB, itemId int64) error {
	removeItemFromTradeCommand := `UPDATE Item SET TradeId = NULL WHERE ItemId = ?;`

	_, err := db.Exec(removeItemFromTradeCommand, itemId)

	return err
}

// Returns whether the item is in the trade.
func IsItemInTrade(db *sql.DB, itemId int64, tradeId int64) (bool, error) {
	itemQuery := `
SELECT ItemId
  FROM Item
 WHERE ItemId = ? AND 
       TradeId = ?;`

	var rowItemId int64

	itemRow := db.QueryRow(itemQuery, itemId)
	if err := itemRow.Scan(&rowItemId); err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

// Returns whether the item is in any trade.
func IsItemInAnyTrade(db *sql.DB, itemId int64) (bool, error) {
	itemQuery := `
SELECT TradeId
  FROM Item
 WHERE ItemId = ?;`

	var tradeId sql.NullInt64

	itemRow := db.QueryRow(itemQuery, itemId)
	if err := itemRow.Scan(&tradeId); err != nil {
		return false, err
	}

	return tradeId.Valid, nil
}
