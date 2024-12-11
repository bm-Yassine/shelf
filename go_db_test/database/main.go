package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"

	"example.com/database/database"
	_ "modernc.org/sqlite"
)

func main() {
	fmt.Println("Server started.")

	db, err := sql.Open("sqlite", `item_exchange.db`)
	if err != nil {
		log.Fatalf("error opening DB: %v\n", err)
	}

	handleInterrupts()

	file_server := http.FileServer(http.Dir("website/"))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("Got %v request:\n", r.Method)
		fmt.Printf("body: %v\n", r.Body)
		fmt.Printf("host: %v\n", r.Host)
		fmt.Printf("form: %v\n", r.Form)

		// that's assuming there's only one thing that POSTs
		// good enough in my book
		if r.Method == "POST" {
			// fmt.Printf("header: %v\n", r.Header)
			userName := r.PostFormValue("username")
			password := r.PostFormValue("password")

			fmt.Printf("username: %v\n", userName)
			fmt.Printf("password: %v\n", password)

			user, err := database.QueryUserByUserNameAndPassword(db, userName, password)
			if err != nil {
				// log.Fatalf("error while logging in: %v", err)
				fmt.Printf("error while logging in: %v\n", err)
			} else {
				fmt.Printf("Successfully logged in as %+v\n", user)
			}

			w.Header().Add("login-res", fmt.Sprintf("%v", err == nil))
			w.Write([]byte(fmt.Sprintf("Welcome, %s!", user)))
		}

		file_server.ServeHTTP(w, r)
	})

	http.ListenAndServe(":80", nil)
}

type Options struct {
	doQuery      bool
	doAdd        bool
	doLogIn      bool
	userName     string
	userPassword string
}

func parseArgs() (Options, error) {
	args := os.Args

	var options Options

	// no args
	if len(args) <= 1 {
		printHelpMessage()
	} else {
		command := args[1]
		if command == "query" {
			options.doQuery = true
		} else if len(args) >= 4 {
			options.userName = args[2]
			options.userPassword = args[3]

			options.doAdd = command == "add"
			options.doLogIn = command == "login"
		} else {
			return options, fmt.Errorf("improper command-line arguments")
		}
	}

	return options, nil
}

func printHelpMessage() {
	fmt.Println("Usage: database command [arguments]")
	fmt.Println("Commands:")
	fmt.Println("query\t\t\tPrint all users in the database")
	fmt.Println("add username password\tAdd a new user with the provided credentials to the database")
	fmt.Println("login username password\tLog in as user with the provided credentials")
}

// Exits the process and prints a message when the process receives an interrupt
//
// Basically just print message when process is killed, so it looks nice
func handleInterrupts() {
	c := make(chan os.Signal, 1)

	signal.Notify(c, os.Interrupt)

	go func() {
		for range c {
			fmt.Println("Server stopped.")
			os.Exit(0)
		}
	}()
}
