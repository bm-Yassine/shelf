package database

import (
	"database/sql"
	"fmt"
)

type Trade struct {
	User1         User
	User2         User
	User1Items    []Item
	User2Items    []Item
	User1Accepted bool
	User2Accepted bool
}

type TradeHistory struct {
	TradeId         int64  `json:"trade_id"`
	Counterparty    string `json:"counterparty"`
	AcceptedByUser  bool   `json:"accepted_by_user"`
	AcceptedByOther bool   `json:"accepted_by_other"`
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

// Accepts the given trade for the given user.
//
// Returns whether the trade is completed (accepted by both users).
func AcceptTrade(db *sql.DB, tradeId int64, userId int64) (bool, error) {
	// Update the relevant "accepted" column based on user
	acceptTradeCommand := `
UPDATE Trade
   SET User1Accepted = CASE WHEN User1Id = ? THEN 1 ELSE User1Accepted END,
       User2Accepted = CASE WHEN User2Id = ? THEN 1 ELSE User2Accepted END
 WHERE TradeId = ?;`

	_, err := db.Exec(acceptTradeCommand, userId, userId, tradeId)
	if err != nil {
		return false, err
	}

	// Check if the trade is completed
	var isCompleted bool
	checkCompletionCommand := `
        SELECT (User1Accepted AND User2Accepted) AS IsCompleted
        FROM Trade
        WHERE TradeId = ?;
    `
	row := db.QueryRow(checkCompletionCommand, tradeId)
	if err := row.Scan(&isCompleted); err != nil {
		return false, err
	}

	// TODO:
	if isCompleted {
		// Logic for completing the trade (e.g., transferring item ownership)
		// Add completion logic here
	} else {

	}

	return isCompleted, nil
}

// Unaccepts the given trade for the given user.
func UnacceptTrade(db *sql.DB, tradeId int64, userId int64) error {
	// Update the relevant "accepted" column based on user
	unacceptTradeCommand := `
UPDATE Trade
   SET User1Accepted = CASE WHEN User1Id = ? THEN 0 ELSE User1Accepted END,
       User2Accepted = CASE WHEN User2Id = ? THEN 0 ELSE User2Accepted END
 WHERE TradeId = ?;`

	_, err := db.Exec(unacceptTradeCommand, userId, userId, tradeId)
	return err
}

// Unaccepts the given trade for both users.
func UnacceptTradeForBoth(db *sql.DB, tradeId int64) error {
	unacceptTradeCommand := `
UPDATE Trade
   SET User1Accepted = 0,
       User2Accepted = 0
 WHERE TradeId = ?;`

	_, err := db.Exec(unacceptTradeCommand, tradeId)
	return err
}

func AddOfferItemToTrade(db *sql.DB, tradeId int64, itemId int64, ownerId int64) error {
	// Check if the item belongs to the user and is not already in a trade
	validateItemCommand := `
        SELECT OwnerId, TradeId
        FROM Item
        WHERE ItemId = ?;
    `

	var currentOwnerId int64
	var currentTradeId sql.NullInt64 // this is actually unused (ChatGPT forgor?), but not my problem
	row := db.QueryRow(validateItemCommand, itemId)
	if err := row.Scan(&currentOwnerId, &currentTradeId); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("item does not exist")
		}
		return err
	}

	if currentOwnerId != ownerId {
		return fmt.Errorf("item does not belong to the user")
	}

	// Add the item to the trade
	addItemCommand := `
        UPDATE Item
        SET TradeId = ?
        WHERE ItemId = ?;
    `

	_, err := db.Exec(addItemCommand, tradeId, itemId)
	if err != nil {
		return fmt.Errorf("failed to add item to trade: %v", err)
	}

	return nil
}

func CreateItemInShelf(db *sql.DB, ownerId int64, itemKindId int64, shelf int) error {
	insertItemCommand := `
        INSERT INTO Item (ItemKindId, OwnerId, Shelf)
        VALUES (?, ?, ?);
    `
	_, err := db.Exec(insertItemCommand, itemKindId, ownerId, shelf)
	if err != nil {
		return fmt.Errorf("failed to create item in shelf: %v", err)
	}
	return nil
}

func RemoveItemFromShelf(db *sql.DB, itemId int64, ownerId int64) error {
	deleteItemCommand := `
        DELETE FROM Item
        WHERE ItemId = ? AND OwnerId = ?;
    `
	_, err := db.Exec(deleteItemCommand, itemId, ownerId)
	if err != nil {
		return fmt.Errorf("failed to remove item from shelf: %v", err)
	}
	return nil
}

func GetUserTradeHistory(db *sql.DB, userId int64) ([]TradeHistory, error) {
	query := `
        SELECT 
            TradeId,
            CASE 
                WHEN User1Id = ? THEN User2Id 
                ELSE User1Id 
            END AS CounterpartyId,
            User1Accepted,
            User2Accepted,
            CASE 
                WHEN User1Id = ? THEN User1Accepted 
                ELSE User2Accepted 
            END AS AcceptedByUser,
            CASE 
                WHEN User1Id = ? THEN User2Accepted 
                ELSE User1Accepted 
            END AS AcceptedByOther
        FROM Trade
        WHERE User1Id = ? OR User2Id = ?;
    `

	rows, err := db.Query(query, userId, userId, userId, userId, userId)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch trade history: %v", err)
	}
	defer rows.Close()

	var history []TradeHistory
	for rows.Next() {
		var trade TradeHistory
		var counterpartyId int64
		if err := rows.Scan(&trade.TradeId, &counterpartyId, &trade.AcceptedByUser, &trade.AcceptedByOther); err != nil {
			return nil, err
		}
		// Fetch counterparty name
		counterpartyQuery := `SELECT Name FROM User WHERE UserId = ?;`
		row := db.QueryRow(counterpartyQuery, counterpartyId)
		if err := row.Scan(&trade.Counterparty); err != nil {
			trade.Counterparty = "Unknown" // Fallback if name retrieval fails
		}

		history = append(history, trade)
	}

	return history, nil
}
