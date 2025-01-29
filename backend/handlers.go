package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	database "server/db"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func prepareResponse(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
	w.Header().Set("Access-Control-Allow-Credentials", "true")
}

func getCookie(w http.ResponseWriter, r *http.Request, name string) (*http.Cookie, error) {
	cookie, err := r.Cookie(name)
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			w.Write([]byte("Cookie not found"))
		} else {
			log.Println("Could not acquire cookie", err)
		}
		return nil, err
	}
	return cookie, nil
}

func setCookie(w http.ResponseWriter, name, value string, duration time.Duration) {
	expire := time.Now().Add(duration)
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Expires: expire})
}

func (app *app) postLogin(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	err := r.ParseForm()
	if err != nil {
		w.Write([]byte("Error parsing post"))
	}

	login := r.FormValue("login")
	password := r.FormValue("password")

	user, err := database.GetUserHash(app.DB, login)
	if err != nil {
		w.Write([]byte("Could not login"))
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user), []byte(password)); err != nil {
		log.Println(err)
		w.Write([]byte("Could not login"))
	} else {
		setCookie(w, "login", login, 5*time.Minute)
		setCookie(w, "password", user, 5*time.Minute)

		w.Write([]byte("Logged in"))
	}
}

func (app *app) postRegister(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	err := r.ParseForm()
	if err != nil {
		w.Write([]byte("Error parsing post"))
	}

	login := r.FormValue("login")
	password := r.FormValue("password")

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 12)

	_, err = database.AddUser(app.DB, login, string(hashedPassword))
	if err != nil {
		w.Write([]byte("Could not create a new user"))
	} else {
		// in future will use http codes
		w.Write([]byte("Created an account: " + login))
	}
}

func (app *app) getLogin(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)

	cookieLogin, err := getCookie(w, r, "login")
	if err != nil {
		return
	}

	cookiePassword, err := getCookie(w, r, "password")
	if err != nil {
		return
	}

	_, err = database.GetUserByNameAndPassword(app.DB, cookieLogin.Value, cookiePassword.Value)
	if err != nil {
		w.Write([]byte("no cookie for you"))
	} else {
		w.Write([]byte("You are logged in as: " + cookieLogin.Value))
	}
}

func (app *app) getUser(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)
	w.Header().Set("Content-Type", "application/json")

	userName := r.PathValue("name")

	user, err := database.GetUserByName(app.DB, userName)
	if err != nil {
		w.Write([]byte(fmt.Sprint(err)))
		return
	}

	type Shelf struct {
		Wishlist  []database.Item
		Offerlist []database.Item
	}

	wishlist, err := database.GetUserWishlist(app.DB, user.Id)
	if err != nil {
		w.Write([]byte(fmt.Sprint(err)))
	}
	offerlist, err := database.GetUserOfferlist(app.DB, user.Id)
	if err != nil {
		w.Write([]byte(fmt.Sprint(err)))
	}

	shelf := Shelf{
		Wishlist:  wishlist,
		Offerlist: offerlist,
	}

	shelfJson, err := json.Marshal(shelf)
	if err != nil {
		w.Write([]byte(fmt.Sprintln(err)))
	}

	w.Write(shelfJson)
}

func (app *app) getSearch(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)
	w.Header().Set("Content-Type", "application/json")

	itemName := r.FormValue("name")
	itemName = strings.ReplaceAll(itemName, "%20", " ")

	items, err := database.GetItemsWithNameStartingWith(app.DB, itemName)
	if err != nil {
		w.Write([]byte(fmt.Sprint(err)))
	}

	itemsJson, err := json.Marshal(items)
	if err != nil {
		w.Write([]byte(fmt.Sprintln(err)))
	}

	w.Write(itemsJson)
}

func (app *app) acceptTradeHandler(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		TradeId int64 `json:"trade_id"`
		UserId  int64 `json:"user_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	err := database.AcceptTrade(app.DB, payload.TradeId, payload.UserId)
	if err != nil {
		http.Error(w, "Failed to accept trade: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Trade accepted"))
}

func (app *app) addItemToTradeHandler(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		TradeId int64 `json:"trade_id"`
		ItemId  int64 `json:"item_id"`
		UserId  int64 `json:"user_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	err := database.AddOfferItemToTrade(app.DB, payload.TradeId, payload.ItemId, payload.UserId)
	if err != nil {
		http.Error(w, "Failed to add item to trade: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Item added to trade"))
}

func (app *app) createItemHandler(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		OwnerId    int64 `json:"owner_id"`
		ItemKindId int64 `json:"item_kind_id"`
		Shelf      int   `json:"shelf"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	err := database.CreateItemInShelf(app.DB, payload.OwnerId, payload.ItemKindId, payload.Shelf)
	if err != nil {
		http.Error(w, "Failed to create item: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Item created successfully"))
}

func (app *app) removeItemHandler(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		ItemId  int64 `json:"item_id"`
		OwnerId int64 `json:"owner_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	err := database.RemoveItemFromShelf(app.DB, payload.ItemId, payload.OwnerId)
	if err != nil {
		http.Error(w, "Failed to remove item: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Item removed successfully"))
}

func (app *app) getTradeHistoryHandler(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	userIdStr := r.URL.Query().Get("user_id")
	if userIdStr == "" {
		http.Error(w, "Missing user_id parameter", http.StatusBadRequest)
		return
	}

	userId, err := strconv.ParseInt(userIdStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid user_id parameter", http.StatusBadRequest)
		return
	}

	trades, err := database.GetUserTradeHistory(app.DB, userId)
	if err != nil {
		http.Error(w, "Failed to fetch trade history: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response, err := json.Marshal(trades)
	if err != nil {
		http.Error(w, "Failed to serialize trade history", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(response)
}
