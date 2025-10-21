package database

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func InitDatabaseConnection() {
	var err error
	dsn := "root:P@ssw0rd@tcp(127.0.0.1:3306)/coursedb?parseTime=true"
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		fmt.Printf("Error connecting to the database: %v\n", err)
	}

	err = DB.Ping()
	if err != nil {
		fmt.Printf("Error pinging the database: %v\n", err)
	}

	fmt.Println("Connected to the database successfully!")
}

func CloseDatabaseConnection() {
	err := DB.Close()
	if err != nil {
		fmt.Printf("Error closing the database connection: %v\n", err)
	}
	fmt.Println("Database connection closed successfully!")
}
