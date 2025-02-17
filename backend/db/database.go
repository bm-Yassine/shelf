package database

import (
	"database/sql"
	"fmt"
	"slices"
	"sort"
)

type MatchingUserData struct {
	Id        int64
	Name      string
	Score     int
	Wishlist  []Item
	Offerlist []Item
}

// Returns other users' info along with score.
// Score is calculated based on how many matches there are in current user's and the other user's corresponding shelf.
// Only users with non-zero score are returned.
func GetOtherUsersScore(db *sql.DB, targetUserId int64) ([]MatchingUserData, error) {
	otherUsersIdsQuery := `
SELECT UserId, Name
  FROM User
 WHERE UserId != ?;`

	otherUsersIdsRows, err := db.Query(otherUsersIdsQuery, targetUserId)
	if err != nil {
		return nil, fmt.Errorf("error with query: %v", err)
	}

	otherUsersIds := []int64{}
	otherUsersNames := []string{}

	for otherUsersIdsRows.Next() {
		var otherUserId int64
		var otherUserName string

		if err := otherUsersIdsRows.Scan(&otherUserId, &otherUserName); err != nil {
			return nil, fmt.Errorf("error while scanning other users' ids: %v", err)
		}
		otherUsersIds = append(otherUsersIds, otherUserId)
		otherUsersNames = append(otherUsersNames, otherUserName)
	}

	otherUsersIdsRows.Close()

	targetUserWishlist, err := GetUserWishlist(db, targetUserId)
	if err != nil {
		return nil, fmt.Errorf("error while getting user wishlist: %v", err)
	}
	targetUserOfferlist, err := GetUserOfferlist(db, targetUserId)
	if err != nil {
		return nil, fmt.Errorf("error while getting user offerlist: %v", err)
	}

	targetUser := MatchingUserData{
		// Id:        targetUserId,
		// Name:      "",
		// Score:     0,
		Wishlist:  targetUserWishlist,
		Offerlist: targetUserOfferlist,
	}

	otherUsers := make([]MatchingUserData, len(otherUsersIds), len(otherUsersIds))

	for i := 0; i < len(otherUsersIds); i++ {
		otherUsers[i].Id = otherUsersIds[i]
		otherUsers[i].Name = otherUsersNames[i]
		otherUsers[i].Score = 0

		wishlist, err := GetUserWishlist(db, otherUsers[i].Id)
		if err != nil {
			return nil, fmt.Errorf("error while getting user wishlist: %v", err)
		}
		offerlist, err := GetUserOfferlist(db, otherUsers[i].Id)
		if err != nil {
			return nil, fmt.Errorf("error while getting user offerlist: %v", err)
		}

		otherUsers[i].Wishlist = wishlist
		otherUsers[i].Offerlist = offerlist
	}

	// calculate score
	for i, otherUser := range otherUsers {
		// our wishlist, their offerlist
		for _, targetWishlistItem := range targetUser.Wishlist {
			for _, otherOfferlistItem := range otherUser.Offerlist {
				if targetWishlistItem.KindId == otherOfferlistItem.KindId {
					otherUsers[i].Score++
					// break // when no break then duplicates in other user's list will add to score
				}
			}
		}
		// our offerlist, their wishlist
		for _, targetOfferlistItem := range targetUser.Offerlist {
			for _, otherWishlistItem := range otherUser.Wishlist {
				if targetOfferlistItem.KindId == otherWishlistItem.KindId {
					otherUsers[i].Score++
					// break
				}

			}
		}
	}

	// highest score first
	sort.Slice(otherUsers, func(i, j int) bool {
		return otherUsers[i].Score > otherUsers[j].Score
	})

	// because filter function is too much for this language
	idx := slices.IndexFunc(otherUsers, func(user MatchingUserData) bool {
		return user.Score == 0
	})
	// up till first 0
	otherUsers = otherUsers[:idx]

	return otherUsers, nil
}
