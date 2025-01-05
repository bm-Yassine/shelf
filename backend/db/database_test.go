package database

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

const DB_PATH string = `../test.db`

// Helper function to reduce code duplication.
//
// Use this instead of the normal way to reduce clutter.
func openTestDB() *sql.DB {
	db, _ := sql.Open("sqlite", DB_PATH)
	return db
}

// Tests that the above function actually works.
func TestOpenDB(t *testing.T) {
	_, err := sql.Open("sqlite", DB_PATH)
	if err != nil {
		t.Fatalf("error opening DB: %v\n", err)
	}
}

func TestGetUsers(t *testing.T) {
	db := openTestDB()

	users, err := GetUsers(db)
	if err != nil {
		t.Fatalf("error in GetUsers: %v", err)
	}

	expectedNames := []string{
		"Pararos",
		"JackobeN",
		"TheRetard",
		"Robson",
		"Kao",
		"wicio2002",
		"Yassine",
		"test",
	}

	if len(expectedNames) != len(users) {
		t.Fatalf("Expected %v users, got %v", len(expectedNames), len(users))
	}

	for i := range expectedNames {
		expectedName := expectedNames[i]
		user := users[i]
		if expectedName != user.Name {
			t.Fatalf("User %v was expected to be '%v', got '%v'", i, expectedName, user.Name)
		}
	}
}

// TODO: Refactor those two below

func TestGetWishlist(t *testing.T) {
	db := openTestDB()

	const USER_ID int64 = 1

	items, err := GetUserWishlist(db, USER_ID)
	if err != nil {
		t.Fatalf("Error in GetUserWishlist: %v", err)
	}

	expectedItems := []Item{
		{
			Name:     "Nvidia RTX 4090",
			KindTags: []KindTag{{Name: "GPU"}, {Name: "PC part"}},
		},
	}

	if len(expectedItems) != len(items) {
		t.Fatalf("Expected %v items, got %v", len(expectedItems), len(items))
	}

	for i := range expectedItems {
		expectedItem := expectedItems[i]
		item := items[i]
		expectedKindTags := expectedItem.KindTags
		kindTags := item.KindTags

		kindTagsAreSame := true

		if len(expectedKindTags) != len(kindTags) {
			kindTagsAreSame = false
		} else {
			// why the fuck can you not just compare slices
			for i := range expectedKindTags {
				if expectedKindTags[i] != kindTags[i] {
					kindTagsAreSame = false
					break
				}
			}
		}

		if expectedItem.Name != item.Name || !kindTagsAreSame {
			t.Fatalf(
				"Item %v was expected to be ['%v', '%v'], got ['%v', '%v']",
				i,
				expectedItem.Name,
				expectedKindTags,
				item.Name,
				kindTags,
			)
		}
	}
}

func TestOfferlist(t *testing.T) {
	db := openTestDB()

	const USER_ID int64 = 1

	items, err := GetUserOfferlist(db, USER_ID)
	if err != nil {
		t.Fatalf("Error in GetUserOfferlist: %v", err)
	}

	expectedItems := []Item{
		{
			Name:     "Nvidia RTX 3050",
			KindTags: []KindTag{{Name: "GPU"}, {Name: "PC part"}},
		},
		{
			Name:     "AMD Ryzen 5800",
			KindTags: []KindTag{{Name: "CPU"}, {Name: "PC part"}},
		},
	}

	if len(expectedItems) != len(items) {
		t.Fatalf("Expected %v items, got %v", len(expectedItems), len(items))
	}

	for i := range expectedItems {
		expectedItem := expectedItems[i]
		item := items[i]
		expectedKindTags := expectedItem.KindTags
		kindTags := item.KindTags

		kindTagsAreSame := true

		if len(expectedKindTags) != len(kindTags) {
			kindTagsAreSame = false
		} else {
			// why the fuck can you not just compare slices
			for i := range expectedKindTags {
				if expectedKindTags[i] != kindTags[i] {
					kindTagsAreSame = false
					break
				}
			}
		}

		if expectedItem.Name != item.Name || !kindTagsAreSame {
			t.Fatalf(
				"Item %v was expected to be ['%v', '%v'], got ['%v', '%v']",
				i,
				expectedItem.Name,
				expectedKindTags,
				item.Name,
				kindTags,
			)
		}
	}
}

func TestGetItemsWithNameStartingWith(t *testing.T) {
	db := openTestDB()

	const NAME string = "Nvidia"

	items, err := GetItemsWithNameStartingWith(db, NAME)
	if err != nil {
		t.Fatalf("Error in GetUserWishlist: %v", err)
	}

	t.Fatalf("chuj: %v", len(items))

	expectedItems := []Item{
		{
			Name:     "Nvidia RTX 4090",
			KindTags: []KindTag{{Name: "GPU"}, {Name: "PC part"}},
		},
		{
			Name:     "Nvidia RTX 3050",
			KindTags: []KindTag{{Name: "GPU"}, {Name: "PC part"}},
		},
		{
			Name:     "Nvidia RTX 4090",
			KindTags: []KindTag{{Name: "GPU"}, {Name: "PC part"}},
		},
		{
			Name:     "Nvidia RTX 4090",
			KindTags: []KindTag{{Name: "GPU"}, {Name: "PC part"}},
		},
	}

	for i := range expectedItems {
		expectedItem := expectedItems[i]
		item := items[i]
		expectedKindTags := expectedItem.KindTags
		kindTags := item.KindTags

		kindTagsAreSame := true

		if len(expectedKindTags) != len(kindTags) {
			kindTagsAreSame = false
		} else {
			for i := range expectedKindTags {
				if expectedKindTags[i] != kindTags[i] {
					kindTagsAreSame = false
					break
				}
			}
		}

		if expectedItem.Name != item.Name || !kindTagsAreSame {
			t.Fatalf(
				"Item %v was expected to be ['%v', '%v'], got ['%v', '%v']",
				i,
				expectedItem.Name,
				expectedKindTags,
				item.Name,
				kindTags,
			)
		}
	}
}

// NOTE: Should probably be deleted, not sure anymore why i wrote this
func TestSomething(t *testing.T) {
	db := openTestDB()

	// get all offerlist items along with their KindTags of User with id == 1
	query := `
SELECT ItemKind.Name AS ItemName,
       KindTag.Name AS ItemKind
  FROM ItemKind
       JOIN
       Item ON Item.ItemKindId = ItemKind.ItemKindId
       JOIN
       User ON User.UserId = Item.OwnerId
       JOIN
       ItemKindTagRel ON ItemKindTagRel.ItemKindId = ItemKind.ItemKindId
       JOIN
       KindTag ON KindTag.KindTagId = ItemKindTagRel.KindTagId
 WHERE User.UserId = 1 AND 
       Item.Shelf = 1;`

	rows, err := db.Query(query)
	if err != nil {
		t.Fatalf("error with query: %v", err)
	}
	defer rows.Close()

	expectedNames := []string{
		"Nvidia RTX 3050",
		"Nvidia RTX 3050",
		"AMD Ryzen 5800",
		"AMD Ryzen 5800",
	}
	expectedKinds := []string{
		"GPU",
		"PC part",
		"CPU",
		"PC part",
	}
	var itemNames []string
	var itemKinds []string
	for rows.Next() {
		var itemName string
		var itemKind string
		if err := rows.Scan(&itemName, &itemKind); err != nil {
			t.Fatalf("error while scanning: %v", err)
		}
		itemNames = append(itemNames, itemName)
		itemKinds = append(itemKinds, itemKind)
	}

	if len(expectedNames) != len(itemNames) {
		t.Fatalf("Expected %v items, got %v", len(expectedNames), len(itemNames))
	}

	for i := range expectedNames {
		expectedName := expectedNames[i]
		expectedKind := expectedKinds[i]
		itemName := itemNames[i]
		itemKind := itemKinds[i]
		if expectedName != itemName || expectedKind != itemKind {
			t.Fatalf(
				"Item %v was expected to be ['%v', '%v'], got ['%v', '%v']",
				i,
				expectedName,
				expectedKind,
				itemName,
				itemKind,
			)
		}
	}
}
