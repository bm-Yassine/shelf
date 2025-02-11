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

// Expects the following in the form body:
// kindId, ownerId, shelf.
//
// Content-type should be application/x-www-form-urlencoded.
func (app *app) postAddItem(w http.ResponseWriter, r *http.Request) {
	prepareResponse(w)

	err := r.ParseForm()
	if err != nil {
		w.Write([]byte("Error parsing post"))
	}

	kindId, kindErr := strconv.ParseInt(r.FormValue("kindId"), 10, 64)
	ownerId, ownerErr := strconv.ParseInt(r.FormValue("ownerId"), 10, 64)
	shelf, shelfErr := strconv.ParseUint(r.FormValue("shelf"), 10, 8)

	if kindErr != nil || ownerErr != nil || shelfErr != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Errors:\n"))
		w.Write([]byte(fmt.Sprintf("kindId  : %v\n", kindErr)))
		w.Write([]byte(fmt.Sprintf("ownerId : %v\n", ownerErr)))
		w.Write([]byte(fmt.Sprintf("shelf   : %v\n", shelfErr)))
		return
	}

	err = database.AddItem(app.DB, kindId, ownerId, database.Shelf(uint8(shelf)))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprint(err)))
		return
	}

	w.WriteHeader(http.StatusOK)
}

// Expects the following in the form body:
// itemId.
//
// Content-type should be application/x-www-form-urlencoded.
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
}
