package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	router := http.NewServeMux()
	router.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Write([]byte("this is a login page"))
	})
	router.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		err := r.ParseForm()
		if err != nil {
			fmt.Println("Error parsing post")
		}

		login := r.FormValue("login")
		password := r.FormValue("password")

		fmt.Println("Login:")
		fmt.Printf("login: %v\n", login)
		fmt.Printf("password: %v\n", password)
	})
	router.HandleFunc("GET /cookie", func(w http.ResponseWriter, r *http.Request) {
		expire := time.Now().Add(time.Minute)
		cookie := http.Cookie{Name: "csrftoken", Value: "abcd", Expires: expire}
		http.SetCookie(w, &cookie)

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
