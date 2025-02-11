package database

import (
	"database/sql"
	"fmt"
)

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
