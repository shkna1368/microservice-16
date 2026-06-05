package db

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func InitMySQL() {
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		dsn = "user:pass@tcp(mysql:3306)/shipping"
	}
	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Printf("mysql connection error: %v", err)
	}
}
