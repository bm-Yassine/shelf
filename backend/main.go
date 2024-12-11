package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"database/db"
	"database/sql"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", `item_exchange.db`)
	if err != nil {
		log.Fatalf("error opening DB: %v\n", err)
	}

	router := http.NewServeMux()
	router.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Write([]byte("this is a login page"))
	})
	router.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Credentials", "true")  
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusOK)
			return
		}

		err := r.ParseForm()
		if err != nil {
			fmt.Println("Error parsing post")
		}

		login := r.FormValue("login")
		password := r.FormValue("password")

		_, err = database.QueryUserByUserNameAndPassword(db, login, password)
		if err != nil {
			w.Write([]byte("Could not login"))
		} else {
			expire := time.Now().Add(5 * time.Minute)
			cookieLogin := http.Cookie{Name: "login", Value: login, Expires: expire}
			cookiePass := http.Cookie{Name: "password", Value: password, Expires: expire}
			http.SetCookie(w, &cookieLogin)
			http.SetCookie(w, &cookiePass)
			w.Write([]byte("Logged in"))
		}

		fmt.Println("Login:")
		fmt.Printf("login: %v\n", login)
		fmt.Printf("password: %v\n", password)
	})
	router.HandleFunc("GET /cookie", func(w http.ResponseWriter, r *http.Request) {
		expire := time.Now().Add(time.Minute)
		cookie := http.Cookie{Name: "login", Value: "abcd", Expires: expire}
		http.SetCookie(w, &cookie)

	})
	router.HandleFunc("GET /auth", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Credentials", "true")  

		cookieLogin, err := r.Cookie("login")
		if err != nil {
			switch {
			case errors.Is(err, http.ErrNoCookie):
				w.Write([]byte("You are not logged in."))
				//http.Error(w, "cookie not found", http.StatusBadRequest)
			default:
				log.Println(err)
				w.Write([]byte("server error"))
				//http.Error(w, "server error", http.StatusInternalServerError)
			}
			return
		}
		cookiePassword, err := r.Cookie("password")
		if err != nil {
			switch {
			case errors.Is(err, http.ErrNoCookie):
				w.Write([]byte("You are not logged in."))
				//http.Error(w, "cookie not found", http.StatusBadRequest)
			default:
				log.Println(err)
				w.Write([]byte("server error"))
				//http.Error(w, "server error", http.StatusInternalServerError)
			}
			return
		}

		user, err := database.QueryUserByUserNameAndPassword(db, cookieLogin.Value, cookiePassword.Value)
		if err != nil {
			fmt.Printf("Denied access\n")
			w.Write([]byte("no cookie for you"))
		} else {
			fmt.Printf("user did smth %+v\n", user)
			w.Write([]byte("You are logged in as: " + cookieLogin.Value))
		}
	})

	router.HandleFunc("GET /register", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("This is the registration page"))
	})
	router.HandleFunc("POST /register", func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		if err != nil {
			fmt.Println("Error parsing post")
		}

		login := r.FormValue("login")
		password := r.FormValue("password")

		fmt.Println("Register:")
		fmt.Printf("login: %v\n", login)
		fmt.Printf("password: %v\n", password)
	})

	server := http.Server{
		Addr:    ":8080",
		Handler: router,
	}
	log.Println("Server started on port :8080")
	server.ListenAndServe()
}
