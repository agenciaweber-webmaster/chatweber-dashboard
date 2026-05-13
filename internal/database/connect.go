package database

import (
	"chatadmin/internal/env"
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

func connect() *sql.DB {
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		env.Data["DB_USER"],
		env.Data["DB_PASS"],
		env.Data["DB_HOST"],
		env.Data["DB_NAME"])
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		panic(err)
	}
	return db
}
