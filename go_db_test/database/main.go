package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/signal"

	"example.com/database/database"
	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", `item_exchange.db`)
	if err != nil {
		log.Fatalf("error opening DB: %v\n", err)
	}

	options, err := parseArgs()
	if err != nil {
		log.Fatalln(err)
	}

	if options.doQuery {
		fmt.Println("--- Querying users ---")

		users, err := database.QueryUsers(db)
		if err != nil {
			log.Fatalf("error in QueryUsers: %v", err)
		}

		fmt.Println("Users in the table:")
		for i, user := range users {
			fmt.Printf("%v: %+v\n", i, user)
		}
	} else if options.doAdd {
		fmt.Println("--- Adding new user ---")

		id, err := database.AddUserRaw(db, options.userName, options.userPassword)
		if err != nil {
			log.Fatalf("error in AddUserRaw: %v", err)
		}

		fmt.Printf("Added new user with UserId: %v", id)
	} else if options.doLogIn {
		fmt.Println("--- Logging in ---")

		user, err := database.QueryUserByUserNameAndPassword(db, options.userName, options.userPassword)
		if err != nil {
			log.Fatalf("error while logging in: %v", err)
		}

		fmt.Printf("Successfully logged in as %+v", user)
	}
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
