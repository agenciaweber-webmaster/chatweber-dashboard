package database

import (
	"chatadmin/internal/env"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

var db *sql.DB

func init() {
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		env.Data["DB_USER"],
		env.Data["DB_PASS"],
		env.Data["DB_HOST"],
		env.Data["DB_NAME"])

	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}

	// configurações do pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
}

func connect() *sql.DB {
	return db
}
