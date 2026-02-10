package main

import (
	"database/sql"
	"fmt"
	"log"
)

var openBasicDB = sql.Open

// GetUserNameByID fetches a user name without an explicit transaction.
func GetUserNameByID(db *sql.DB, id int64) (string, error) {
	var name string
	err := db.QueryRow("SELECT name FROM users WHERE id = ?", id).Scan(&name)
	if err != nil {
		return "", err
	}

	return name, nil
}

func main() {
	db, err := openBasicDB("mysql", "user:pass@tcp(localhost:3306)/app_db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	name, err := GetUserNameByID(db, int64(1))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("user name:", name)
}
