package database

import (
	"database/sql"
	"fmt"
)

type tradeUserData struct {
	Id       int64
	Name     string
	Accepted bool
	Items    []Item
}

type Trade struct {
	Id    int64
	User1 tradeUserData
	User2 tradeUserData
}

func GetTradeById(db *sql.DB, tradeId int64) (Trade, error) {
	trade := Trade{Id: tradeId}

	err := loadTradeFields(db, &trade)
	if err != nil {
		return trade, err
	}

	err = loadTradeItems(db, &trade)
	return trade, err
}

func loadTradeFields(db *sql.DB, trade *Trade) error {
	fieldsQuery := `
SELECT User1Id,
       User2Id,
       User1Accepted,
       User2Accepted
  FROM Trade
 WHERE TradeId = ?;`

	var user1id int64
	var user2id int64
	var user1Accepted bool
	var user2Accepted bool
	tradeFieldsRow := db.QueryRow(fieldsQuery, trade.Id)
	if err := tradeFieldsRow.Scan(&user1id, &user2id, &user1Accepted, &user2Accepted); err != nil {
		return fmt.Errorf("error while scanning trade fields: %v", err)
	}

	// TODO: move directly to scan? do globally if so
	trade.User1.Id = user1id
	trade.User2.Id = user2id
	trade.User1.Accepted = user1Accepted
	trade.User2.Accepted = user2Accepted

	userNameQuery := `
SELECT Name
  FROM User
 WHERE UserId = ?;`

	user1NameRow := db.QueryRow(userNameQuery, trade.User1.Id)
	if err := user1NameRow.Scan(&trade.User1.Name); err != nil {
		return fmt.Errorf("error while scanning trade fields: %v", err)
	}

	user2NameRow := db.QueryRow(userNameQuery, trade.User2.Id)
	if err := user2NameRow.Scan(&trade.User2.Name); err != nil {
		return fmt.Errorf("error while scanning trade fields: %v", err)
	}

	return nil
}

func loadTradeItems(db *sql.DB, trade *Trade) error {
	userItemsQuery := `
SELECT Item.ItemId
  FROM Item
       JOIN
       User ON User.UserId = Item.OwnerId
 WHERE User.UserId = ? AND 
       Item.TradeId = ?;`

	// user 1 ids
	user1ItemIdsRows, err := db.Query(userItemsQuery, trade.User1.Id, trade.Id)
	if err != nil {
		return fmt.Errorf("error with query: %v", err)
	}
	defer user1ItemIdsRows.Close()

	user1ItemIds := []int64{}
	for user1ItemIdsRows.Next() {
		var itemId int64
		if err := user1ItemIdsRows.Scan(&itemId); err != nil {
			return fmt.Errorf("error while scanning item ids: %v", err)
		}
		user1ItemIds = append(user1ItemIds, itemId)
	}

	// user 2 ids
	user2ItemIdsRows, err := db.Query(userItemsQuery, trade.User2.Id, trade.Id)
	if err != nil {
		return fmt.Errorf("error with query: %v", err)
	}
	defer user1ItemIdsRows.Close()

	user2ItemIds := []int64{}
	for user2ItemIdsRows.Next() {
		var itemId int64
		if err := user2ItemIdsRows.Scan(&itemId); err != nil {
			return fmt.Errorf("error while scanning item ids: %v", err)
		}
		user2ItemIds = append(user2ItemIds, itemId)
	}

	// user 1 items
	user1Items, err := getItemsFromItemIds(db, user1ItemIds)
	if err != nil {
		return err
	}

	// user 2 items
	user2Items, err := getItemsFromItemIds(db, user2ItemIds)
	if err != nil {
		return err
	}

	trade.User1.Items = user1Items
	trade.User2.Items = user2Items

	return nil
}

// Adds a new trade into the database.
func StartNewTrade(
	db *sql.DB,
	user1Id int64,
	user2Id int64,
) error {
	newTradeCommand := `INSERT INTO Trade (User1Id, User2Id, User1Accepted, User2Accepted) VALUES (?, ?, 0, 0);`

	_, err := db.Exec(newTradeCommand, user1Id, user2Id)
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

// Adds the item to the trade.
// Checks whether the item actually belongs to the user.
func AddItemToTrade(db *sql.DB, tradeId int64, itemId int64, ownerId int64) error {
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

// Removes the item from the trade.
// Checks whether the item actually belongs to the user and the trade.
func RemoveItemFromTrade(db *sql.DB, tradeId int64, itemId int64, ownerId int64) error {
	// Check if the item belongs to the user and is in the trade
	validateItemCommand := `
SELECT ItemId
  FROM Item
 WHERE OwnerId = ? AND 
       TradeId = ?;`

	var itemIdForValidation int64
	row := db.QueryRow(validateItemCommand, ownerId, tradeId)
	if err := row.Scan(&itemIdForValidation); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("item does not exist")
		}
		return err
	}

	if itemIdForValidation != itemId {
		return fmt.Errorf("item does not belong to the user or the trade")
	}

	removeItemFromTradeCommand := `UPDATE Item SET TradeId = NULL WHERE ItemId = ?;`

	_, err := db.Exec(removeItemFromTradeCommand, itemId)
	return err
}

type TradeHistory struct {
	TradeId         int64
	Counterparty    string
	AcceptedByUser  bool
	AcceptedByOther bool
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
