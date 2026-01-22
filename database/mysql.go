package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

var DB *sql.DB

func ConnectDB() {
	loadEnv := godotenv.Load()
	if loadEnv != nil {
		log.Fatal("Error loading .env file")
	}

	dsn := os.Getenv("dbUser") + ":" + os.Getenv("dbPass") + "@tcp(" + os.Getenv("dbHost") + ":" + os.Getenv("dbPort") + ")/" + os.Getenv("dbName")

	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("ERROR", err)
	}
	err = DB.Ping()
	if err != nil {
		log.Fatal("ERROR", err)
	}

	log.Println("Database connected successfully")
}
