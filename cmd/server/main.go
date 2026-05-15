package main

import (
	"database/sql"
	"log"
	"time"

	"minimal-service/internal/app"
	"minimal-service/internal/config"

	_ "github.com/lib/pq"
)

const (
	dbMaxRetries = 30
	dbRetryDelay = 3 * time.Second
)

func main() {
	dbCfg := config.LoadDB()

	conn, err := sql.Open("postgres", dbCfg.DSN())
	if err != nil {
		log.Fatalf("sql.Open: %v", err)
	}
	defer conn.Close()

	for i := 1; i <= dbMaxRetries; i++ {
		if err = conn.Ping(); err == nil {
			break
		}
		log.Printf("db.Ping attempt %d/%d failed: %v — retrying in %s", i, dbMaxRetries, err, dbRetryDelay)
		if i == dbMaxRetries {
			log.Fatalf("could not connect to PostgreSQL after %d attempts", dbMaxRetries)
		}
		time.Sleep(dbRetryDelay)
	}
	log.Println("Connected to PostgreSQL")

	app.Run(":8000", conn)
}
