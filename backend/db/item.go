package database

import (
	"database/sql"
	"fmt"
)

// High-level information about an item.
//
// This is not how items are stored in the database.
type Item struct {
	Id    int64
	Shelf Shelf
	// From ItemKind table
	KindId int64
	Name   string
	// From Tag table
	// Tags []Tag
	// From KindTag table
	KindTags []KindTag
}

// A template for an item.
//
// ItemKind to Item (in the database) is what a class is to an object.
// type ItemKind struct {
// }

// Tag for Item.
// type Tag struct {
// }

// Tag for ItemKind.
type KindTag struct {
	Id   int64
	Name string
}

type ItemWithOwner struct {
	OwnerId int64
	Owner   string
	Item    Item
}

// Gets all items with names (taken from ItemKind) starting with `name`.
func GetItemsWithNameStartingWith(db *sql.DB, name string) ([]ItemWithOwner, error) {
	// NOTE: this function is probably unoptimized due to reuse of getItemsFromItemIds

	itemIdQuery := `
SELECT Item.ItemId,
       User.UserId,
       User.Name
  FROM ItemKind
       JOIN
       Item ON ItemKind.ItemKindId = Item.ItemKindId
       JOIN
       User ON User.UserId = Item.OwnerId
 WHERE ItemKind.Name LIKE ?
 ORDER BY User.Name;`

	itemIds := []int64{}
	userIds := []int64{}
	userNames := []string{}

	itemIdRows, err := db.Query(itemIdQuery, name+"%")
	if err != nil {
		return nil, fmt.Errorf("error with query: %v", err)
	}
	defer itemIdRows.Close()

	for itemIdRows.Next() {
		var itemId int64
		var userId int64
		var userName string

		if err := itemIdRows.Scan(&itemId, &userId, &userName); err != nil {
			return nil, fmt.Errorf("error while scanning item ids: %v", err)
		}
		itemIds = append(itemIds, itemId)
		userIds = append(userIds, userId)
		userNames = append(userNames, userName)
	}

	items, err := getItemsFromItemIds(db, itemIds)
	if err != nil {
		return nil, err
	}

	itemsWithOwners := []ItemWithOwner{}

	for i := range items {
		itemWithOwner := ItemWithOwner{userIds[i], userNames[i], items[i]}
		itemsWithOwners = append(itemsWithOwners, itemWithOwner)
	}

	return itemsWithOwners, nil
}

// Gets the ids of a user's items on the specifed shelf.
func getUserItemIds(db *sql.DB, userId int64, shelf Shelf) ([]int64, error) {
	// retrieve all item ids
	itemIdQuery := `
SELECT Item.ItemId
  FROM Item
       JOIN
       User ON Item.OwnerId = User.UserId
 WHERE Item.Shelf = ? AND
       User.UserId = ?;`

	itemIdRows, err := db.Query(itemIdQuery, shelf, userId)
	if err != nil {
		return nil, fmt.Errorf("error with query: %v", err)
	}
	defer itemIdRows.Close()

	itemIds := []int64{}

	for itemIdRows.Next() {
		var id int64
		if err := itemIdRows.Scan(&id); err != nil {
			return nil, fmt.Errorf("error while scanning item ids: %v", err)
		}
		itemIds = append(itemIds, id)
	}

	return itemIds, nil
}

// Gets ids of all items with the given KindTag.
func getItemIdsWithKindTag(db *sql.DB, kindTagId int64) ([]int64, error) {
	itemIdQuery := `
SELECT Item.ItemId
  FROM Item
       JOIN
       ItemKind ON ItemKind.ItemKindId = Item.ItemKindId
       JOIN
       ItemKindTagRel ON ItemKindTagRel.ItemKindId = ItemKind.ItemKindId
       JOIN
       KindTag ON KindTag.KindTagId = ItemKindTagRel.KindTagId
 WHERE KindTag.KindTagId = ?;`

	itemIdRows, err := db.Query(itemIdQuery, kindTagId)
	if err != nil {
		return nil, fmt.Errorf("error with query: %v", err)
	}
	defer itemIdRows.Close()

	itemIds := []int64{}

	for itemIdRows.Next() {
		var itemId int64

		if err := itemIdRows.Scan(&itemId); err != nil {
			return nil, fmt.Errorf("error while scanning item ids: %v", err)
		}
		itemIds = append(itemIds, itemId)
	}

	return itemIds, nil
}

// Sets the Shelf, KindId and Name fields of the passed item.
func loadItemFields(db *sql.DB, item *Item, itemId int64) error {
	nameQuery := `
SELECT Item.Shelf,
       ItemKind.ItemKindId,
       ItemKind.Name
  FROM ItemKind
       JOIN
       Item ON Item.ItemKindId = ItemKind.ItemKindId
 WHERE Item.ItemId = ?;`

	var itemShelf Shelf
	var itemKindId int64
	var itemName string
	itemNameRow := db.QueryRow(nameQuery, itemId)
	if err := itemNameRow.Scan(&itemShelf, &itemKindId, &itemName); err != nil {
		return fmt.Errorf("error while scanning item names: %v", err)
	}

	item.Shelf = itemShelf
	item.KindId = itemKindId
	item.Name = itemName

	return nil
}

// Sets the KindTags field of the passed item.
func loadItemKindTags(db *sql.DB, item *Item, itemId int64) error {
	kindTagQuery := `
SELECT KindTag.KindTagId, KindTag.Name
  FROM KindTag
       JOIN
       ItemKindTagRel ON ItemKindTagRel.KindTagId = KindTag.KindTagId
       JOIN
       ItemKind ON ItemKind.ItemKindId = ItemKindTagRel.ItemKindId
       JOIN
       Item ON Item.ItemKindId = ItemKind.ItemKindId
 WHERE Item.ItemId = ?;`

	kindTags := []KindTag{}
	kindTagNameRows, err := db.Query(kindTagQuery, itemId)
	if err != nil {
		return fmt.Errorf("error with query: %v", err)
	}
	defer kindTagNameRows.Close()

	for kindTagNameRows.Next() {
		var kindTagId int64
		var kindTagName string
		if err := kindTagNameRows.Scan(&kindTagId, &kindTagName); err != nil {
			return fmt.Errorf("error while scanning kind tags: %v", err)
		}
		kindTag := KindTag{
			Id:   kindTagId,
			Name: kindTagName,
		}
		kindTags = append(kindTags, kindTag)
	}
	item.KindTags = kindTags

	return nil
}

// Gets the Items associated with the specified item IDs.
func getItemsFromItemIds(db *sql.DB, itemIds []int64) ([]Item, error) {
	items := make([]Item, len(itemIds))

	for i, itemId := range itemIds {
		items[i].Id = itemId
		err := loadItemFields(db, &items[i], itemId)
		if err != nil {
			return nil, err
		}
	}
	for i, itemId := range itemIds {
		err := loadItemKindTags(db, &items[i], itemId)
		if err != nil {
			return nil, err
		}
	}

	return items, nil
}

// Adds a new item to the database.
func AddItem(db *sql.DB, itemKindId int64, ownerId int64, shelf Shelf) error {
	_, err := db.Exec(`INSERT INTO Item (ItemKindId, OwnerId, Shelf, TradeId) VALUES (?, ?, ?, NULL);`)

	if err != nil {
		return fmt.Errorf("error while inserting: %v", err)
	}

	return nil
}

// Deletes the item with the specied id.
func DeleteItem(db *sql.DB, itemId int64) error {
	itemDeleteCommand := `DELETE FROM Item WHERE ItemId = ?;`

	_, err := db.Exec(itemDeleteCommand, itemId)
	if err != nil {
		return fmt.Errorf("error while deleting: %v", err)
	}

	return nil
}

// Moves the item from the wishlist to the offerlist and vice versa.
func ChangeItemShelf(db *sql.DB, itemId int64) error {
	updateCommand := `
UPDATE Item
   SET Shelf = 1 - Shelf
 WHERE ItemId = ?;`

	_, err := db.Exec(updateCommand, itemId)

	return err
}
