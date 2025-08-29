package main

import (
	"database/sql"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
)


func createDatabase() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "accounts.db")
	if err != nil {
		fmt.Errorf("failed to open database: %v", err)
		return nil, err
	}

	// ping db
	if err := db.Ping(); err != nil {
		fmt.Errorf("failed to ping database: %v", err)
		return nil, err
	}
	return db, nil
}

func closeDatabase(db *sql.DB) error {
	return db.Close()
}


func createTable(db *sql.DB) error {
	sql_stmt := `CREATE TABLE IF NOT EXISTS accounts 
	(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL,
		password TEXT NOT NULL
	)`

	_, err := db.Exec(sql_stmt)
	if err != nil {
		fmt.Errorf("failed to create table: %v", err)
		return err
	}
	return nil
}


func InsertAccount(db *sql.DB, account *Account) error {
	stmt, err := db.Prepare(`INSERT INTO accounts (username, password) VALUES (?, ?)`)
	if err != nil {
		fmt.Errorf("failed to prepare statement: %v", err)
		return err
	}
	defer stmt.Close()
	_, err = stmt.Exec(account.Username, account.Password)
	if err != nil {
		fmt.Errorf("failed to insert account: %v", err)
		return err
	}
	return nil
}


func GetAccount(db *sql.DB, username string) {

}