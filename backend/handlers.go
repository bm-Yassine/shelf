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
		setCookie(w, "login", login, time.Hour)
		setCookie(w, "password", user, time.Hour)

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

// Returns all the item kinds in the database.
func (app *app) getItemKinds(w http.ResponseWriter, _ *http.Request) {
	prepareResponse(w)
	w.Header().Set("Content-Type", "application/json")

	itemKinds, err := database.GetItemKinds(app.DB)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("Failed to get item kinds: %v", err)))
		return
	}

	itemKindsJson, err := json.Marshal(itemKinds)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("JSON conversion had a stroke: %v", err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(itemKindsJson)
}

// Adds an item to the database.
//
// Expects the following in the form body:
// kindId, owner, shelf.
//
// Content-type: application/x-www-form-urlencoded.
func (app *app) postCreateItem(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)

	err := r.ParseForm()
	if err != nil {
		w.Write([]byte("Error parsing post"))
	}

	kindId, kindErr := strconv.ParseInt(r.FormValue("kindId"), 10, 64)
	shelf, shelfErr := strconv.ParseUint(r.FormValue("shelf"), 10, 8)

	if kindErr != nil || shelfErr != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Errors:\n"))
		w.Write([]byte(fmt.Sprintf("kindId : %v\n", kindErr)))
		w.Write([]byte(fmt.Sprintf("shelf  : %v\n", shelfErr)))
		return
	}

	owner := r.FormValue("owner")
	ownerUser, err := database.GetUserByName(app.DB, owner)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprint(err)))
		return
	}

	err = database.CreateItem(app.DB, kindId, ownerUser.Id, database.Shelf(uint8(shelf)))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprint(err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Item added"))
}

// Deletes an item from the database.
//
// Expects the following in the form body:
// itemId.
//
// Content-type: application/x-www-form-urlencoded.
func (app *app) postDeleteItem(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)

	err := r.ParseForm()
	if err != nil {
		w.Write([]byte("Error parsing post"))
	}

	itemId, err := strconv.ParseInt(r.FormValue("itemId"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(fmt.Sprint(err)))
		return
	}

	err = database.DeleteItem(app.DB, itemId)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprint(err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Item deleted"))
}

// Adds a kind tag to an item.
//
// Expects the following in the form body:
// kindTagId, itemId.
//
// Content-type: application/x-www-form-urlencoded.
func (app *app) postAddKindTag(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)

	err := r.ParseForm()
	if err != nil {
		w.Write([]byte("Error parsing post"))
	}

	kindTagId, kindTagErr := strconv.ParseInt(r.FormValue("kindTagId"), 10, 64)
	itemId, itemErr := strconv.ParseInt(r.FormValue("itemId"), 10, 64)

	if kindTagErr != nil || itemErr != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Errors:\n"))
		w.Write([]byte(fmt.Sprintf("kindTagId : %v\n", kindTagErr)))
		w.Write([]byte(fmt.Sprintf("itemId    : %v\n", itemErr)))
		return
	}

	err = database.AddKindTagToItem(app.DB, kindTagId, itemId)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprint(err)))
		return
	}

	w.WriteHeader(http.StatusOK)
}

// Begins a trade between 2 users.
//
// Expects the following in the form body:
// user1, user2. Both are names (not ids).
//
// Content-type: application/x-www-form-urlencoded.
func (app *app) postBeginTrade(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)

	user1Err := r.ParseForm()
	if user1Err != nil {
		w.Write([]byte("Error parsing post"))
	}

	user1Name := r.FormValue("user1")
	user2Name := r.FormValue("user2")

	user1, user1Err := database.GetUserByName(app.DB, user1Name)
	user2, user2Err := database.GetUserByName(app.DB, user2Name)

	if user1Err != nil || user2Err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Errors:\n"))
		w.Write([]byte(fmt.Sprintf("user1 : %v\n", user1Err)))
		w.Write([]byte(fmt.Sprintf("user2 : %v\n", user2Err)))
		return
	}

	newTradeId, err := database.StartNewTrade(app.DB, user1.Id, user2.Id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("Failed to start trade: %v", err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf("Trade began with id %v", newTradeId)))
}

// Accepts a trade for a user.
//
// Expects the following in the form body:
// tradeId, userId.
//
// Content-type: application/x-www-form-urlencoded.
func (app *app) postAcceptTrade(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)

	err := r.ParseForm()
	if err != nil {
		w.Write([]byte("Error parsing post"))
	}

	tradeId, tradeErr := strconv.ParseInt(r.FormValue("tradeId"), 10, 64)
	userId, userErr := strconv.ParseInt(r.FormValue("userId"), 10, 64)

	if tradeErr != nil || userErr != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Errors:\n"))
		w.Write([]byte(fmt.Sprintf("tradeId : %v\n", tradeErr)))
		w.Write([]byte(fmt.Sprintf("userId  : %v\n", userErr)))
		return
	}

	tradeCompleted, err := database.AcceptTrade(app.DB, tradeId, userId)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("Failed to accept trade: %v", err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	if !tradeCompleted {
		w.Write([]byte("Trade accepted"))
	} else {
		w.Write([]byte("Trade accepted and completed"))
	}
}

// Unaccepts a trade for users.
// Can unaccept for one or both users at once.
//
// Expects the following in the form body:
//
// tradeId,
//
// userId (optional) - if this is not present or empty, then the trade is unaccepted for both users.
// Otherwise, for the specified user.
//
// Content-type: application/x-www-form-urlencoded.
func (app *app) postUnacceptTrade(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)

	err := r.ParseForm()
	if err != nil {
		w.Write([]byte("Error parsing post"))
	}

	userIdStr := r.FormValue("userId")
	tradeId, tradeErr := strconv.ParseInt(r.FormValue("tradeId"), 10, 64)

	if tradeErr != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(fmt.Sprintf("tradeId : %v\n", tradeErr)))
		return
	}

	// if no userId then unaccept for both, else for the specifed user
	if userIdStr == "" {
		err = database.UnacceptTradeForBoth(app.DB, tradeId)
	} else {
		userId, userErr := strconv.ParseInt(userIdStr, 10, 64)
		if userErr != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(fmt.Sprintf("tradeId : %v\n", tradeErr)))
			return
		}

		err = database.UnacceptTrade(app.DB, tradeId, userId)
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("Failed to unaccept trade: %v", err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Trade unaccepted"))
}

// Adds an item to a trade on a user's side.
//
// Expects the following in the form body:
// tradeId, userId, itemId.
//
// Content-type: application/x-www-form-urlencoded.
func (app *app) postAddItemToTrade(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)

	err := r.ParseForm()
	if err != nil {
		w.Write([]byte("Error parsing post"))
	}

	tradeId, tradeErr := strconv.ParseInt(r.FormValue("tradeId"), 10, 64)
	userId, userErr := strconv.ParseInt(r.FormValue("userId"), 10, 64)
	itemId, itemErr := strconv.ParseInt(r.FormValue("itemId"), 10, 64)

	if tradeErr != nil || userErr != nil || itemErr != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Errors:\n"))
		w.Write([]byte(fmt.Sprintf("tradeId : %v\n", tradeErr)))
		w.Write([]byte(fmt.Sprintf("userId  : %v\n", userErr)))
		w.Write([]byte(fmt.Sprintf("itemId  : %v\n", itemErr)))
		return
	}

	err = database.AddItemToTrade(app.DB, tradeId, itemId, userId)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("Failed to add item to trade: %v", err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Item added to trade"))
}

// Removes an item from a trade on a user's side.
//
// Expects the following in the form body:
// tradeId, userId, itemId.
//
// Content-type: application/x-www-form-urlencoded.
func (app *app) postRemoveItemFromTrade(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)

	err := r.ParseForm()
	if err != nil {
		w.Write([]byte("Error parsing post"))
	}

	tradeId, tradeErr := strconv.ParseInt(r.FormValue("tradeId"), 10, 64)
	userId, userErr := strconv.ParseInt(r.FormValue("userId"), 10, 64)
	itemId, itemErr := strconv.ParseInt(r.FormValue("itemId"), 10, 64)

	if tradeErr != nil || userErr != nil || itemErr != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Errors:\n"))
		w.Write([]byte(fmt.Sprintf("tradeId : %v\n", tradeErr)))
		w.Write([]byte(fmt.Sprintf("userId  : %v\n", userErr)))
		w.Write([]byte(fmt.Sprintf("itemId  : %v\n", itemErr)))
		return
	}

	err = database.RemoveItemFromTrade(app.DB, tradeId, itemId, userId)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("Failed to remove item from trade: %v", err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Item removed from trade"))
}

// Return trades involving a user. The user may be either User1 or User2.
//
// Takes a query parameter (optional):
// status - all|current|past.
// If the parameter is omitted or empty - same as all.
func (app *app) getTrades(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)
	w.Header().Set("Content-Type", "application/json")

	userName := r.PathValue("name")
	user, err := database.GetUserByName(app.DB, userName)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("Failed to get user by name: %v", err)))
		return
	}

	tradeStatus, err := database.TradeStatusFromString(r.FormValue("status"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(fmt.Sprintf("Invalid trade status: %v", err)))
		return
	}

	trades, err := database.GetUserTrades(app.DB, user.Id, tradeStatus)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("Failed to get user trades: %v", err)))
		return
	}

	tradesJson, err := json.Marshal(trades)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("JSON conversion had a stroke: %v", err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(tradesJson)
}

// Returns information about a trade.
func (app *app) getTrade(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)
	w.Header().Set("Content-Type", "application/json")

	tradeId, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(fmt.Sprintf("id : %v\n", err)))
		return
	}

	trade, err := database.GetTradeById(app.DB, tradeId)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("Couldn't get trade with specifed id: %v", err)))
		return
	}

	tradeJson, err := json.Marshal(trade)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("JSON conversion had a stroke: %v", err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(tradeJson)
}

// Returns other users' info along with score.
// Score is calculated based on how many matches there are in current user's and the other user's corresponding shelf.
// Only users with non-zero score are returned.
//
// Gets the current user from cookies.
func (app *app) getMatchUsers(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)
	w.Header().Set("Content-Type", "application/json")

	cookieLogin, err := getCookie(w, r, "login")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprint(err)))
		return
	}
	userName := cookieLogin.Value

	targetUser, err := database.GetUserByName(app.DB, userName)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("Failed to get user by name: %v", err)))
		return
	}

	otherUserData, err := database.GetOtherUsersScore(app.DB, targetUser.Id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("Failed to get other users' score: %v", err)))
		return
	}

	otherUserDataJson, err := json.Marshal(otherUserData)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("JSON conversion had a stroke: %v", err)))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(otherUserDataJson)
}
