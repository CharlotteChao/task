package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	MySQLDSN   string
	ServerPort string
)

func Init() error {
	// Load .env file if it exists
	godotenv.Load()

	dsn, err := getMysqlDSN()
	if err != nil {
		return err
	}
	MySQLDSN = dsn

	// Set server port
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
	ServerPort = port

	return nil
}

// getMysqlDSN generates the MySQL DSN string from environment variables
func getMysqlDSN() (string, error) {
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
	}

	portStr := os.Getenv("DB_PORT")
	if portStr == "" {
		portStr = "3306"
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return "", fmt.Errorf("error parsing DB_PORT: %w", err)
	}

	user := os.Getenv("DB_USER")
	if user == "" {
		return "", fmt.Errorf("DB_USER environment variable is required")
	}

	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		return "", fmt.Errorf("DB_PASSWORD environment variable is required")
	}

	database := os.Getenv("DB_NAME")
	if database == "" {
		return "", fmt.Errorf("DB_NAME environment variable is required")
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user,
		password,
		host,
		port,
		database,
	)

	return dsn, nil
}
