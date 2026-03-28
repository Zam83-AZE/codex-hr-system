package db

import (
    "database/sql"
    "fmt"
    "log"

    _ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func InitDB(dataSourceName string) {
    var err error
    db, err = sql.Open("mysql", dataSourceName)
    if err != nil {
        log.Fatalf("Error opening database: %v", err)
    }

    if err = db.Ping(); err != nil {
        log.Fatalf("Error connecting to database: %v", err)
    }

    fmt.Println("Database connection established")
}

func GetDB() *sql.DB {
    return db
}

func CloseDB() {
    if err := db.Close(); err != nil {
        log.Fatalf("Error closing database: %v", err)
    }
    fmt.Println("Database connection closed")
}