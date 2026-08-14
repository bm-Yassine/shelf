package main

import (
	"errors"
	"net/http"
	"strconv"

	"server/db"
)

// getItems is the browse/search endpoint: everything is filterable through
// the query string (q, seller, category, shelf, condition, tag, mine, saved).
func (a *app) getItems(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	filter := db.ItemFilter{
		Query:     trimmed(query.Get("q")),
		Seller:    trimmed(query.Get("seller")),
		Shelf:     query.Get("shelf"),
		Condition: query.Get("condition"),
		Tag:       trimmed(query.Get("tag")),
		Limit:     60,
	}

	if raw := query.Get("category"); raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil {
			filter.CategoryId = id
		}
	}
	if raw := query.Get("page"); raw != "" {
		if page, err := strconv.Atoi(raw); err == nil && page > 1 {
			filter.Offset = (page - 1) * filter.Limit
		}
	}
	if filter.Shelf != "" && !db.ValidShelf(filter.Shelf) {
		errorJSON(w, http.StatusBadRequest, "shelf must be 'offer' or 'wanted'")
		return
	}

	var viewerId int64
	if user, ok := currentUser(r); ok {
		viewerId = user.Id
		if query.Get("saved") == "true" {
			filter.SavedBy = user.Id
		}
		if query.Get("mine") == "true" {
			filter.Seller = user.Name
		}
		// browsing the catalog shouldn't show your own shelf back to you
		if query.Get("others") == "true" {
			filter.ExcludeOwn = user.Id
		}
	}

	items, err := a.store.Items(filter, viewerId)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not load items")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *app) getItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid item id")
		return
	}

	var viewerId int64
	if user, ok := currentUser(r); ok {
		viewerId = user.Id
	}

	item, err := a.store.ItemById(id, viewerId)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			errorJSON(w, http.StatusNotFound, "no such item")
			return
		}
		errorJSON(w, http.StatusInternalServerError, "could not load the item")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

type itemRequest struct {
	CategoryId  int64    `json:"categoryId"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Condition   string   `json:"condition"`
	Shelf       string   `json:"shelf"`
	Tags        []string `json:"tags"`
}

func (req *itemRequest) validate() string {
	req.Title = trimmed(req.Title)
	req.Description = trimmed(req.Description)

	switch {
	case req.Title == "":
		return "give it a title"
	case len(req.Title) > 120:
		return "that title is too long"
	case req.CategoryId <= 0:
		return "pick a category"
	case req.Shelf == "":
		req.Shelf = db.ShelfOffer
	}
	if !db.ValidShelf(req.Shelf) {
		return "shelf must be 'offer' or 'wanted'"
	}
	if req.Condition == "" {
		req.Condition = "good"
	}
	if !db.ValidCondition(req.Condition) {
		return "condition must be mint, good, fair or worn"
	}
	if len(req.Tags) > 10 {
		return "10 tags is plenty"
	}
	return ""
}

// postItem creates a listing owned by the logged-in user.
//
// The owner comes from the session; the old API took an "owner" form field,
// so anyone could post items onto someone else's shelf.
func (a *app) postItem(w http.ResponseWriter, r *http.Request, user db.User) {
	var req itemRequest
	if err := decodeJSON(w, r, &req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if problem := req.validate(); problem != "" {
		errorJSON(w, http.StatusBadRequest, problem)
		return
	}

	item, err := a.store.CreateItem(
		user.Id, req.CategoryId, req.Title, req.Description, req.Condition, req.Shelf, req.Tags,
	)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not save the item")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (a *app) patchItem(w http.ResponseWriter, r *http.Request, user db.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid item id")
		return
	}

	existing, err := a.store.ItemById(id, user.Id)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "no such item")
		return
	}
	if existing.OwnerId != user.Id {
		errorJSON(w, http.StatusForbidden, "that item isn't yours")
		return
	}

	var req itemRequest
	if err := decodeJSON(w, r, &req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if problem := req.validate(); problem != "" {
		errorJSON(w, http.StatusBadRequest, problem)
		return
	}

	item, err := a.store.UpdateItem(
		id, req.CategoryId, req.Title, req.Description, req.Condition, req.Shelf, req.Tags,
	)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not update the item")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (a *app) deleteItem(w http.ResponseWriter, r *http.Request, user db.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid item id")
		return
	}

	item, err := a.store.ItemById(id, user.Id)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "no such item")
		return
	}
	if item.OwnerId != user.Id {
		errorJSON(w, http.StatusForbidden, "that item isn't yours")
		return
	}

	if err := a.store.DeleteItem(id); err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not delete the item")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (a *app) getCategories(w http.ResponseWriter, _ *http.Request) {
	categories, err := a.store.Categories()
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not load categories")
		return
	}
	writeJSON(w, http.StatusOK, categories)
}

func (a *app) getSellers(w http.ResponseWriter, _ *http.Request) {
	sellers, err := a.store.Sellers()
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not load sellers")
		return
	}
	writeJSON(w, http.StatusOK, sellers)
}

// ------------------------------------------------------------------ saved

func (a *app) putSaved(w http.ResponseWriter, r *http.Request, user db.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid item id")
		return
	}
	if _, err := a.store.ItemById(id, 0); err != nil {
		errorJSON(w, http.StatusNotFound, "no such item")
		return
	}
	if err := a.store.SaveItem(user.Id, id); err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not save the item")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"saved": true})
}

func (a *app) deleteSaved(w http.ResponseWriter, r *http.Request, user db.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid item id")
		return
	}
	if err := a.store.UnsaveItem(user.Id, id); err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not remove the item")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"saved": false})
}

func (a *app) getSaved(w http.ResponseWriter, _ *http.Request, user db.User) {
	items, err := a.store.SavedItems(user.Id)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not load saved items")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

// getUserProfile shows a public profile: username, bio and their listings.
// Contact details are never part of this - those come with an accepted trade.
func (a *app) getUserProfile(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	user, err := a.store.UserByName(name)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "no such user")
		return
	}

	var viewerId int64
	if viewer, ok := currentUser(r); ok {
		viewerId = viewer.Id
	}

	items, err := a.store.Items(db.ItemFilter{Seller: user.Name}, viewerId)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not load their shelf")
		return
	}

	offers := []db.Item{}
	wants := []db.Item{}
	for _, item := range items {
		if item.Shelf == db.ShelfWanted {
			wants = append(wants, item)
		} else {
			offers = append(offers, item)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"user":   user,
		"offers": offers,
		"wants":  wants,
	})
}
