package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time" // Added time package for the sleep function

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
	}
	user := os.Getenv("DB_USER")
	if user == "" {
		user = "postgres"
	}
	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		password = "root"
	}
	dbname := os.Getenv("DB_NAME")
	if dbname == "" {
		dbname = "zks"
	}
	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "5432"
	}

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}

	// --- NEW: Wait for Database to Wake Up ---
	fmt.Println("Waiting for database to become ready...")
	for i := 0; i < 10; i++ {
		err = DB.Ping()
		if err == nil {
			break // Successfully connected!
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatal("Database never became ready:", err)
	}
	fmt.Println("Database is awake!")
	// -----------------------------------------

	// Create Users Table
	_, err = DB.Exec(`
        CREATE TABLE IF NOT EXISTS users (
            id SERIAL PRIMARY KEY,
            username TEXT UNIQUE NOT NULL,
            password_hash TEXT NOT NULL
        );
    `)
	if err != nil {
		log.Fatal("Failed to create users table:", err)
	}

	// Force drop the old secrets table to clear the bad schema
	_, err = DB.Exec("DROP TABLE IF EXISTS secrets;")
	if err != nil {
		fmt.Println("Warning: Could not drop secrets table:", err)
	}

	// Create Secrets Table with correct Primary Key
	_, err = DB.Exec(`
        CREATE TABLE IF NOT EXISTS secrets (
            key TEXT NOT NULL,
            value TEXT NOT NULL,
            user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
            PRIMARY KEY (user_id, key)
        );
    `)
	if err != nil {
		log.Fatal("Failed to create secrets table:", err)
	}

	fmt.Println("✅ Database Connected & Tables Verified!")
}
