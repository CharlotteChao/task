package mysql

import (
	"log"
	"sync"

	"charlotte/task/internal/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	db   *gorm.DB
	once sync.Once
)

// NewDB creates a new GORM database connection using the MySQLDSN from config
func NewDB() *gorm.DB {
	once.Do(func() {
		var err error
		db, err = gorm.Open(mysql.Open(config.MySQLDSN), &gorm.Config{})
		if err != nil {
			log.Fatalf("failed to connect to database: %v", err)
		}
	})

	return db
}
