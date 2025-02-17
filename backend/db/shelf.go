package database

import (
	"database/sql"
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
	itemIds, err := getUserActualItemIds(db, userId, shelf)

	if err != nil {
		return nil, err
	}

	items, err := getItemsFromItemIds(db, itemIds)

	if err != nil {
		return nil, err
	}

	return items, nil
}
