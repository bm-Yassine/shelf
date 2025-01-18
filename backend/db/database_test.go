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
		item := items[i].Item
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

func TestGetKindTagIdsWithNameStartingWith(t *testing.T) {
	db := openTestDB()

	const NAME string = "PC"

	kindTagIds, err := getKindTagIdsWithNameStartingWith(db, NAME)
	if err != nil {
		t.Fatalf("Error in getKindTagIdsWithNameStartingWith: %v", err)
	}

	expectedIds := []int64{6}
	if len(expectedIds) != len(kindTagIds) {
		t.Fatalf("Expected %v items, got %v", len(expectedIds), len(kindTagIds))
	}

	for i := range expectedIds {
		if expectedIds[i] != kindTagIds[i] {
			t.Fatalf("Id was expected to be %v, got %v", expectedIds[i], kindTagIds[i])
		}
	}

}

func TestGetItemIdsWithKindTag(t *testing.T) {
	db := openTestDB()

	const KIND_TAG_ID int64 = 6

	itemIds, err := getItemIdsWithKindTag(db, KIND_TAG_ID)
	if err != nil {
		t.Fatalf("Error in getItemIdsWithKindTag: %v", err)
	}

	expectedIds := []int64{1, 3, 4, 5, 6}
	if len(expectedIds) != len(itemIds) {
		t.Fatalf("Expected %v items, got %v", len(expectedIds), len(itemIds))
	}

	for i := range expectedIds {
		if expectedIds[i] != itemIds[i] {
			t.Fatalf("Id was expected to be %v, got %v", expectedIds[i], itemIds[i])
		}
	}

}

func TestX(t *testing.T) {
	db := openTestDB()

	err := ChangeItemShelf(db, 1)
	if err != nil {
		t.Fatalf("%v", err)
	}
}

// func TestDeleteItem(t *testing.T) {
// 	//
// 	db := openTestDB()
//
// 	const ITEM_NAME string = "Some bike 1"
// 	const USER_NAME string = "Pararos"
//
// 	err := DeleteItem(db, ITEM_NAME, USER_NAME)
// 	if err != nil {
// 		t.Fatalf("Error in DeleteItem: %v", err)
// 	}
// }
