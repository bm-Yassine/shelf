package db

import (
	"database/sql"
	"errors"
	"fmt"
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
SELECT Item.ItemId, Item.OwnerId, User.Name, Item.CategoryId, Category.Name, Category.Emoji,
       Item.Title, Item.Description, Item.Condition, Item.Shelf, Item.Traded, Item.CreatedAt
  FROM Item
       JOIN User ON User.UserId = Item.OwnerId
       JOIN Category ON Category.CategoryId = Item.CategoryId`

func scanItem(rows interface{ Scan(...any) error }) (Item, error) {
	var it Item
	var traded int
	err := rows.Scan(
		&it.Id, &it.OwnerId, &it.OwnerName,
		&it.Category.Id, &it.Category.Name, &it.Category.Emoji,
		&it.Title, &it.Description, &it.Condition, &it.Shelf, &traded, &it.CreatedAt,
	)
	it.Traded = traded == 1
	it.Tags = []string{}
	return it, err
}

// Items runs a filtered search. viewerId (0 when logged out) is used to fill
// in whether each item is saved by the viewer.
func (s *Store) Items(f ItemFilter, viewerId int64) ([]Item, error) {
	var (
		where []string
		args  []any
	)

	if f.Query != "" {
		where = append(where, `(Item.Title LIKE ? OR Item.Description LIKE ?)`)
		like := "%" + f.Query + "%"
		args = append(args, like, like)
	}
	if f.Seller != "" {
		where = append(where, `User.Name = ?`)
		args = append(args, f.Seller)
	}
	if f.CategoryId > 0 {
		where = append(where, `Item.CategoryId = ?`)
		args = append(args, f.CategoryId)
	}
	if f.Shelf != "" {
		where = append(where, `Item.Shelf = ?`)
		args = append(args, f.Shelf)
	}
	if f.Condition != "" {
		where = append(where, `Item.Condition = ?`)
		args = append(args, f.Condition)
	}
	if f.Tag != "" {
		where = append(where, `Item.ItemId IN (
			SELECT ItemTag.ItemId FROM ItemTag
			  JOIN Tag ON Tag.TagId = ItemTag.TagId
			 WHERE Tag.Name = ?)`)
		args = append(args, f.Tag)
	}
	if f.SavedBy > 0 {
		where = append(where, `Item.ItemId IN (SELECT ItemId FROM SavedItem WHERE UserId = ?)`)
		args = append(args, f.SavedBy)
	}
	if f.ExcludeOwn > 0 {
		where = append(where, `Item.OwnerId != ?`)
		args = append(args, f.ExcludeOwn)
	}

	query := itemSelect
	if len(where) > 0 {
		query += "\n WHERE " + strings.Join(where, " AND ")
	}
	query += "\n ORDER BY Item.CreatedAt DESC, Item.ItemId DESC"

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
	row := s.DB.QueryRow(itemSelect+"\n WHERE Item.ItemId = ?", id)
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
	placeholders := make([]string, len(items))
	for i := range items {
		ids[i] = items[i].Id
		placeholders[i] = "?"
		byId[items[i].Id] = &items[i]
	}

	query := `
SELECT ItemTag.ItemId, Tag.Name
  FROM ItemTag
       JOIN Tag ON Tag.TagId = ItemTag.TagId
 WHERE ItemTag.ItemId IN (` + strings.Join(placeholders, ",") + `)`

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
	placeholders := make([]string, len(items))
	byId := make(map[int64]*Item, len(items))
	for i := range items {
		args = append(args, items[i].Id)
		placeholders[i] = "?"
		byId[items[i].Id] = &items[i]
	}

	query := `SELECT ItemId FROM SavedItem WHERE UserId = ? AND ItemId IN (` +
		strings.Join(placeholders, ",") + `)`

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
	res, err := s.DB.Exec(
		`INSERT INTO Item (OwnerId, CategoryId, Title, Description, Condition, Shelf)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		ownerId, categoryId, title, description, condition, shelf,
	)
	if err != nil {
		return Item{}, fmt.Errorf("inserting item: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Item{}, err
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
		if _, err := s.DB.Exec(`INSERT OR IGNORE INTO Tag (Name) VALUES (?)`, tag); err != nil {
			return fmt.Errorf("inserting tag: %w", err)
		}
		var tagId int64
		if err := s.DB.QueryRow(`SELECT TagId FROM Tag WHERE Name = ?`, tag).Scan(&tagId); err != nil {
			return fmt.Errorf("finding tag: %w", err)
		}
		if _, err := s.DB.Exec(
			`INSERT OR IGNORE INTO ItemTag (ItemId, TagId) VALUES (?, ?)`, itemId, tagId,
		); err != nil {
			return fmt.Errorf("linking tag: %w", err)
		}
	}
	return nil
}

// UpdateItem edits a listing. The caller must already have checked ownership.
func (s *Store) UpdateItem(itemId, categoryId int64, title, description, condition, shelf string, tags []string) (Item, error) {
	_, err := s.DB.Exec(
		`UPDATE Item SET CategoryId = ?, Title = ?, Description = ?, Condition = ?, Shelf = ?
		  WHERE ItemId = ?`,
		categoryId, title, description, condition, shelf, itemId,
	)
	if err != nil {
		return Item{}, err
	}
	if _, err := s.DB.Exec(`DELETE FROM ItemTag WHERE ItemId = ?`, itemId); err != nil {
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
	_, err := s.DB.Exec(`DELETE FROM Item WHERE ItemId = ?`, itemId)
	return err
}

func (s *Store) Categories() ([]Category, error) {
	rows, err := s.DB.Query(`SELECT CategoryId, Name, Emoji FROM Category ORDER BY CategoryId`)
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
SELECT DISTINCT User.Name
  FROM Item JOIN User ON User.UserId = Item.OwnerId
 ORDER BY User.Name COLLATE NOCASE`)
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
