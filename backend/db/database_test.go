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
