package db

import (
	"fmt"
	"strings"
)

// Collector is someone whose shelf suggests they know a corner of the catalog:
// the more they have listed that matches a search, the more likely they can
// answer a question about it.
//
// Deliberately no email or phone here. Contact details are only ever released
// through an accepted trade - see TradeById.
type Collector struct {
	Name    string   `json:"name"`
	Matches int      `json:"matches"`
	Samples []string `json:"samples"` // a few of their matching listings
}

// titleSeparator is the ASCII unit separator, used to glue titles together in
// SQL and split them again here. Safer than a comma or a pipe, which people
// actually type into titles.
const titleSeparator = "\x1f"

// KnowledgeableCollectors ranks people by how much of the filter they match.
func (s *Store) KnowledgeableCollectors(f ItemFilter, limit int) ([]Collector, error) {
	if limit <= 0 {
		limit = 5
	}

	where, args := f.conditions()
	query := `
SELECT "user".name, COUNT(*) AS matches,
       string_agg(item.title, '` + titleSeparator + `' ORDER BY item.createdat DESC)
  FROM item
       JOIN "user" ON "user".userid = item.ownerid
       JOIN category ON category.categoryid = item.categoryid`
	if len(where) > 0 {
		query += "\n WHERE " + strings.Join(where, " AND ")
	}
	query += fmt.Sprintf(`
 GROUP BY "user".name
 ORDER BY matches DESC, "user".name
 LIMIT %d`, limit)

	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("ranking collectors: %w", err)
	}
	defer rows.Close()

	collectors := []Collector{}
	for rows.Next() {
		var (
			c      Collector
			titles string
		)
		if err := rows.Scan(&c.Name, &c.Matches, &titles); err != nil {
			return nil, err
		}
		c.Samples = strings.Split(titles, titleSeparator)
		if len(c.Samples) > 3 {
			c.Samples = c.Samples[:3]
		}
		collectors = append(collectors, c)
	}
	return collectors, rows.Err()
}
