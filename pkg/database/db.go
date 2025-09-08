package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func ConnectMySql() *sql.DB {

	err := godotenv.Load(".env")

	if err != nil {
		log.Printf("Warning: .env file not found, relying on system env variables")
	}

	user := os.Getenv("MYSQLUSER")
	password := os.Getenv("MYSQLPASSWORD")
	host := os.Getenv("MYSQLHOST")
	port := os.Getenv("MYSQLPORT")
	database := os.Getenv("MYSQLDATABASE")

	if host == "" || port == "" {
		log.Fatalf("MYSQLHOST or MYSQLPORT is empty, check your .env file")
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", user, password, host, port, database)

	db, err := sql.Open("mysql", dsn)

	if err != nil {
		log.Fatalf("failed to connect to MySQL: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	} else {
		log.Printf("success connecting to database :)")
	}
	return db
}
