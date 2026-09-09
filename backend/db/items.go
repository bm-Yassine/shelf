package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ItemFilter drives the browse/search screen. Every field is optional;
// whatever is set gets ANDed together.
type ItemFilter struct {
	Query      string // matches title or description
	Seller     string // owner's username
	CategoryId int64
	Shelf      string // offer | wanted
	Condition  string
	Tag        string
	SavedBy    int64 // only items saved by this user
	ExcludeOwn int64 // hide this user's own items (browsing others' shelves)
	Limit      int
	Offset     int
}

const itemSelect = `
SELECT item.itemid, item.ownerid, "user".name, item.categoryid, category.name, category.emoji,
       item.title, item.description, item.condition, item.shelf, item.traded,
       to_char(item.createdat, ` + tsFormat + `)
  FROM item
       JOIN "user" ON "user".userid = item.ownerid
       JOIN category ON category.categoryid = item.categoryid`

func scanItem(rows interface{ Scan(...any) error }) (Item, error) {
	var it Item
	err := rows.Scan(
		&it.Id, &it.OwnerId, &it.OwnerName,
		&it.Category.Id, &it.Category.Name, &it.Category.Emoji,
		&it.Title, &it.Description, &it.Condition, &it.Shelf, &it.Traded, &it.CreatedAt,
	)
	it.Tags = []string{}
	return it, err
}

// placeholders builds "$1, $2, ..." starting at `from`, for an IN clause.
func placeholders(count, from int) string {
	parts := make([]string, count)
	for i := range parts {
		parts[i] = "$" + strconv.Itoa(from+i)
	}
	return strings.Join(parts, ",")
}

// conditions turns the filter into SQL fragments plus the arguments they need.
// Shared by the item search and the collector ranking, so the two can never
// disagree about what "matching" means.
func (f ItemFilter) conditions() (where []string, args []any) {
	next := func() string {
		return "$" + strconv.Itoa(len(args)+1)
	}

	if f.Query != "" {
		like := "%" + f.Query + "%"
		where = append(where, fmt.Sprintf("(item.title ILIKE %s OR item.description ILIKE %s)", next(), "$"+strconv.Itoa(len(args)+2)))
		args = append(args, like, like)
	}
	if f.Seller != "" {
		where = append(where, `lower("user".name) = lower(`+next()+`)`)
		args = append(args, f.Seller)
	}
	if f.CategoryId > 0 {
		where = append(where, `item.categoryid = `+next())
		args = append(args, f.CategoryId)
	}
	if f.Shelf != "" {
		where = append(where, `item.shelf = `+next())
		args = append(args, f.Shelf)
	}
	if f.Condition != "" {
		where = append(where, `item.condition = `+next())
		args = append(args, f.Condition)
	}
	if f.Tag != "" {
		where = append(where, `item.itemid IN (
			SELECT itemtag.itemid FROM itemtag
			  JOIN tag ON tag.tagid = itemtag.tagid
			 WHERE lower(tag.name) = lower(`+next()+`))`)
		args = append(args, f.Tag)
	}
	if f.SavedBy > 0 {
		where = append(where, `item.itemid IN (SELECT itemid FROM saveditem WHERE userid = `+next()+`)`)
		args = append(args, f.SavedBy)
	}
	if f.ExcludeOwn > 0 {
		where = append(where, `item.ownerid <> `+next())
		args = append(args, f.ExcludeOwn)
	}
	return where, args
}

// Items runs a filtered search. viewerId (0 when logged out) is used to fill
// in whether each item is saved by the viewer.
func (s *Store) Items(f ItemFilter, viewerId int64) ([]Item, error) {
	where, args := f.conditions()

	query := itemSelect
	if len(where) > 0 {
		query += "\n WHERE " + strings.Join(where, " AND ")
	}
	query += "\n ORDER BY item.createdat DESC, item.itemid DESC"

	if f.Limit > 0 {
		query += fmt.Sprintf("\n LIMIT %d OFFSET %d", f.Limit, f.Offset)
	}

	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying items: %w", err)
	}
	defer rows.Close()

	items := []Item{}
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning item: %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if err := s.attachTags(items); err != nil {
		return nil, err
	}
	if viewerId > 0 {
		if err := s.attachSaved(items, viewerId); err != nil {
			return nil, err
		}
	}
	return items, nil
}

func (s *Store) ItemById(id int64, viewerId int64) (Item, error) {
	row := s.DB.QueryRow(itemSelect+"\n WHERE item.itemid = $1", id)
	it, err := scanItem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Item{}, ErrNotFound
	}
	if err != nil {
		return Item{}, err
	}

	items := []Item{it}
	if err := s.attachTags(items); err != nil {
		return Item{}, err
	}
	if viewerId > 0 {
		if err := s.attachSaved(items, viewerId); err != nil {
			return Item{}, err
		}
	}
	return items[0], nil
}

// attachTags fills Tags for a batch of items in one query.
func (s *Store) attachTags(items []Item) error {
	if len(items) == 0 {
		return nil
	}

	ids := make([]any, len(items))
	byId := make(map[int64]*Item, len(items))
	for i := range items {
		ids[i] = items[i].Id
		byId[items[i].Id] = &items[i]
	}

	query := `
SELECT itemtag.itemid, tag.name
  FROM itemtag
       JOIN tag ON tag.tagid = itemtag.tagid
 WHERE itemtag.itemid IN (` + placeholders(len(items), 1) + `)`

	rows, err := s.DB.Query(query, ids...)
	if err != nil {
		return fmt.Errorf("querying tags: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var itemId int64
		var tag string
		if err := rows.Scan(&itemId, &tag); err != nil {
			return err
		}
		if it, ok := byId[itemId]; ok {
			it.Tags = append(it.Tags, tag)
		}
	}
	return rows.Err()
}

// attachSaved marks which of these items the viewer has saved.
func (s *Store) attachSaved(items []Item, viewerId int64) error {
	if len(items) == 0 {
		return nil
	}

	args := make([]any, 0, len(items)+1)
	args = append(args, viewerId)
	byId := make(map[int64]*Item, len(items))
	for i := range items {
		args = append(args, items[i].Id)
		byId[items[i].Id] = &items[i]
	}

	query := `SELECT itemid FROM saveditem WHERE userid = $1 AND itemid IN (` +
		placeholders(len(items), 2) + `)`

	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return fmt.Errorf("querying saved: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var itemId int64
		if err := rows.Scan(&itemId); err != nil {
			return err
		}
		if it, ok := byId[itemId]; ok {
			it.Saved = true
		}
	}
	return rows.Err()
}

// CreateItem adds a listing owned by ownerId.
func (s *Store) CreateItem(ownerId, categoryId int64, title, description, condition, shelf string, tags []string) (Item, error) {
	var id int64
	err := s.DB.QueryRow(
		`INSERT INTO item (ownerid, categoryid, title, description, condition, shelf)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING itemid`,
		ownerId, categoryId, title, description, condition, shelf,
	).Scan(&id)
	if err != nil {
		return Item{}, fmt.Errorf("inserting item: %w", err)
	}

	if err := s.setItemTags(id, tags); err != nil {
		return Item{}, err
	}
	return s.ItemById(id, ownerId)
}

func (s *Store) setItemTags(itemId int64, tags []string) error {
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}

		var tagId int64
		// find it case-insensitively first, insert only when it's new
		err := s.DB.QueryRow(`SELECT tagid FROM tag WHERE lower(name) = lower($1)`, tag).Scan(&tagId)
		if errors.Is(err, sql.ErrNoRows) {
			if err := s.DB.QueryRow(
				`INSERT INTO tag (name) VALUES ($1) RETURNING tagid`, tag,
			).Scan(&tagId); err != nil {
				return fmt.Errorf("inserting tag: %w", err)
			}
		} else if err != nil {
			return fmt.Errorf("finding tag: %w", err)
		}

		if _, err := s.DB.Exec(
			`INSERT INTO itemtag (itemid, tagid) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			itemId, tagId,
		); err != nil {
			return fmt.Errorf("linking tag: %w", err)
		}
	}
	return nil
}

// UpdateItem edits a listing. The caller must already have checked ownership.
func (s *Store) UpdateItem(itemId, categoryId int64, title, description, condition, shelf string, tags []string) (Item, error) {
	_, err := s.DB.Exec(
		`UPDATE item SET categoryid = $1, title = $2, description = $3, condition = $4, shelf = $5
		  WHERE itemid = $6`,
		categoryId, title, description, condition, shelf, itemId,
	)
	if err != nil {
		return Item{}, err
	}
	if _, err := s.DB.Exec(`DELETE FROM itemtag WHERE itemid = $1`, itemId); err != nil {
		return Item{}, err
	}
	if err := s.setItemTags(itemId, tags); err != nil {
		return Item{}, err
	}
	return s.ItemById(itemId, 0)
}

// DeleteItem removes a single listing by id. Ownership is checked by the caller.
//
// The old version deleted by (item name, user name), which wiped every item
// with the same name the user owned.
func (s *Store) DeleteItem(itemId int64) error {
	_, err := s.DB.Exec(`DELETE FROM item WHERE itemid = $1`, itemId)
	return err
}

func (s *Store) Categories() ([]Category, error) {
	rows, err := s.DB.Query(`SELECT categoryid, name, emoji FROM category ORDER BY categoryid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []Category{}
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.Id, &c.Name, &c.Emoji); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

// Sellers lists users who currently have at least one listing, for the filter.
func (s *Store) Sellers() ([]string, error) {
	rows, err := s.DB.Query(`
SELECT DISTINCT "user".name
  FROM item JOIN "user" ON "user".userid = item.ownerid
 ORDER BY "user".name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}
