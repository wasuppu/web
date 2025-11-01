package mydb

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func init() {
	db, _ = sql.Open("mysql", "admin:admin@tcp(localhost:3306)/fileserver?charset=utf8")
	db.SetMaxOpenConns(100)
	err := db.Ping()
	if err != nil {
		fmt.Println("Failed to connect to mysql, err:", err)
		_ = db.Close()
		os.Exit(1)
	}
}

func DBConn() *sql.DB {
	return db
}
