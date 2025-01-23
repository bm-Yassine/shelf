package database

import (
	"database/sql"
	"fmt"
)

// Wishlist or Offerlist.
//
// NOTE: Idk if this should be called "Shelf", "List" might be more appropriate.
type Shelf uint8

const (
	// The items the user wants to give away.
	Wishlist Shelf = iota
	// The items the user wants to get.
	Offerlist
)

// NOTE: The fields in all structs below should probably be private

// A user. Has the same representation as in the database.
type User struct {
	Id       int64
	Name     string
	Password string
}

// High-level information about an item.
//
// This is not how items are stored in the database.
type Item struct {
	Id int64
	// From ItemKind table
	Name string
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
	Name string
}

func GetUsers(db *sql.DB) ([]User, error) {
	users := []User{}

	rows, err := db.Query("SELECT * FROM User;")
	if err != nil {
		return nil, fmt.Errorf("error with query: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var user User
		if err := rows.Scan(&user.Id, &user.Name, &user.Password); err != nil {
			return nil, fmt.Errorf("error while scanning: %v", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during iteration: %v", err)
	}

	return users, nil
}

// Gets the user with the given username.
//
// Returns the user if found, [sql.ErrNoRows] otherwise.
func GetUserByName(db *sql.DB, userName string) (User, error) {
	var user User

	row := db.QueryRow("SELECT * FROM User WHERE Name = ?", userName)
	if err := row.Scan(&user.Id, &user.Name, &user.Password); err != nil {
		if err == sql.ErrNoRows {
			return user, fmt.Errorf("no user with username: '%v'", userName)
		}
		return user, fmt.Errorf("error while scanning: %v", err)
	}

	return user, nil
}

// Gets the user with the given username and password.
//
// Returns the user if found, [sql.ErrNoRows] otherwise.
func GetUserByNameAndPassword(db *sql.DB, userName string, password string) (User, error) {
	var user User

	row := db.QueryRow("SELECT * FROM User WHERE Name = ? AND Password = ?", userName, password)
	if err := row.Scan(&user.Id, &user.Name, &user.Password); err != nil {
		if err == sql.ErrNoRows {
			return user, fmt.Errorf("no user with username: '%v' and password: '%v'", userName, password)
		}
		return user, fmt.Errorf("error while scanning: %v", err)
	}

	return user, nil
}

// TODO: Maybe add GetUserShelf (for both lists at once)

// Gets the wishlist of the user with the specified userId.
func GetUserWishlist(db *sql.DB, userId int64) ([]Item, error) {
	return getUserList(db, userId, Wishlist)
}

// Gets the offerlist of the user with the specified userId.
func GetUserOfferlist(db *sql.DB, userId int64) ([]Item, error) {
	return getUserList(db, userId, Offerlist)
}

// Gets the specified list (Wishlist or Offerlist) of the user with the specified userId.
func getUserList(db *sql.DB, userId int64, shelf Shelf) ([]Item, error) {
	itemIds, err := getUserItemIds(db, userId, shelf)

	if err != nil {
		return nil, err
	}

	items, err := getItemsFromItemIds(db, itemIds)

	if err != nil {
		return nil, err
	}

	return items, nil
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

func loadItemName(db *sql.DB, item *Item, itemId int64) error {
	nameQuery := `
SELECT ItemKind.Name
  FROM ItemKind
       JOIN
       Item ON Item.ItemKindId = ItemKind.ItemKindId
 WHERE Item.ItemId = ?;`

	var itemName string
	itemNameRow := db.QueryRow(nameQuery, itemId)
	if err := itemNameRow.Scan(&itemName); err != nil {
		return fmt.Errorf("error while scanning item names: %v", err)
	}

	item.Name = itemName

	return nil
}

func loadItemKindTags(db *sql.DB, item *Item, itemId int64) error {
	kindTagQuery := `
SELECT KindTag.Name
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
		var kindTagName string
		if err := kindTagNameRows.Scan(&kindTagName); err != nil {
			return fmt.Errorf("error while scanning kind tags: %v", err)
		}
		kindTag := KindTag{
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
		err := loadItemName(db, &items[i], itemId)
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

type ItemWithOwner struct {
	Owner string
	Item  Item
}

// Gets all items with names (taken from ItemKind) starting with `name`.
func GetItemsWithNameStartingWith(db *sql.DB, name string) ([]ItemWithOwner, error) {
	// NOTE: this function is probably unoptimized due to reuse of getItemsFromItemIds

	itemIdQuery := `
SELECT Item.ItemId,
       User.Name
  FROM ItemKind
       JOIN
       Item ON ItemKind.ItemKindId = Item.ItemKindId
       JOIN
       User ON User.UserId = Item.OwnerId
 WHERE ItemKind.Name LIKE ?
 ORDER BY User.Name;`

	itemIds := []int64{}
	userNames := []string{}

	itemIdRows, err := db.Query(itemIdQuery, name+"%")
	if err != nil {
		return nil, fmt.Errorf("error with query: %v", err)
	}
	defer itemIdRows.Close()

	for itemIdRows.Next() {
		var itemId int64
		var userName string

		if err := itemIdRows.Scan(&itemId, &userName); err != nil {
			return nil, fmt.Errorf("error while scanning item ids: %v", err)
		}
		itemIds = append(itemIds, itemId)
		userNames = append(userNames, userName)
	}

	items, err := getItemsFromItemIds(db, itemIds)
	if err != nil {
		return nil, err
	}

	itemsWithOwners := []ItemWithOwner{}

	for i := range items {
		itemWithOwner := ItemWithOwner{userNames[i], items[i]}
		itemsWithOwners = append(itemsWithOwners, itemWithOwner)
	}

	return itemsWithOwners, nil
}

// Gets ids of all KindTags with names starting with `name`.
func getKindTagIdsWithNameStartingWith(db *sql.DB, name string) ([]int64, error) {
	kindTagIdQuery := `
SELECT KindTagId
  FROM KindTag
 WHERE Name LIKE ?;`

	kindTagIdRows, err := db.Query(kindTagIdQuery, name+"%")
	if err != nil {
		return nil, fmt.Errorf("error with query: %v", err)
	}
	defer kindTagIdRows.Close()

	kindTagIds := []int64{}

	for kindTagIdRows.Next() {
		var kindTagId int64

		if err := kindTagIdRows.Scan(&kindTagId); err != nil {
			return nil, fmt.Errorf("error while scanning kind tag ids: %v", err)
		}
		kindTagIds = append(kindTagIds, kindTagId)
	}

	return kindTagIds, nil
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

// Moves the item from the wishlist to the offerlist and vice versa.
func ChangeItemShelf(db *sql.DB, itemId int64) error {
	updateCommand := `
UPDATE Item
   SET Shelf = 1 - Shelf
 WHERE ItemId = ?;`

	_, err := db.Exec(updateCommand, itemId)

	return err
}

// Adds a new user with the specified username and password.
//
// Returns the id of the newly added user if successful,
// or an error when there already is a user with the given username in the database.
func AddUser(db *sql.DB, userName string, password string) (int64, error) {
	result, err := db.Exec("INSERT INTO User (Name, Password) VALUES (?, ?)", userName, password)
	if err != nil {
		return 0, fmt.Errorf("error while inserting: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("error with last index: %v", err)
	}

	return id, nil
}

func GetUserHash(db *sql.DB, userName string) (string, error) {
	var passwordHash string
	query := "SELECT Password FROM User WHERE Name = ?"

	row := db.QueryRow(query, userName)
	if err := row.Scan(&passwordHash); err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("no user with username: '%v'", userName)
		}
		return "", fmt.Errorf("error while scanning: %v", err)
	}

	return passwordHash, nil
}

// WARN: This deletes ALL items with the given name owned by the user with the given username.
// This is due to frontend not having enough information about the item.
// Best way to solve this would be to send the ItemId to the frontend.
func DeleteItem(db *sql.DB, itemName string, userName string) error {
	itemDeleteCommand := `
DELETE FROM Item
      WHERE ItemId IN (
    SELECT Item.ItemId
      FROM Item
           JOIN
           ItemKind ON ItemKind.ItemKindId = Item.ItemKindId
           JOIN
           User ON User.UserId = Item.OwnerId
     WHERE ItemKind.Name = ? AND 
           User.Name = ?
);`

	_, err := db.Exec(itemDeleteCommand, itemName, userName)
	if err != nil {
		return fmt.Errorf("error while deleting: %v", err)
	}

	return nil
}
