package config

import (
	env "ReviewService/config/env"
	"database/sql"
	"fmt"

	"github.com/go-sql-driver/mysql" // Blank import to register the mysql driver with database/sql
)

// SetupDB initializes the MySQL database connection pool.
// It retrieves database credentials from environment variables using the env utility.
func SetupDB() (*sql.DB, error) {

	// Configure DB parameters via the mysql driver's connection config map
	cfg := mysql.NewConfig()

	// Load values falling back to hardcoded defaults for local development
	cfg.User = env.GetString("DB_USER", "root")
	cfg.Passwd = env.GetString("DB_PASSWORD", "Maclocal12345") // Local Dev Password
	cfg.Net = env.GetString("DB_NET", "tcp")
	cfg.Addr = env.GetString("DB_ADDR", "127.0.0.1:3306")
	cfg.DBName = env.GetString("DBName", "airbnb_reviews")

	fmt.Println("Connecting to database:", cfg.DBName, cfg.FormatDSN())

	// Open does not actually establish a connection to the database.
	// It just validates the arguments and prepares connection data.
	db, err := sql.Open("mysql", cfg.FormatDSN())

	if err != nil {
		fmt.Println("Error connecting to database:", err)
		return nil, err
	}

	fmt.Println("Trying to connect to database...")
	
	// Ping forces a connection to the database to ensure our credentials are correct
	// and the database is accessible before returning.
	pingErr := db.Ping()
	if pingErr != nil {
		fmt.Println("Error pinging database:", pingErr)
		return nil, pingErr
	}
	
	fmt.Println("Connected to database successfully:", cfg.DBName)

	return db, nil
}