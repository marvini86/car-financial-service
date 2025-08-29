package db

import (
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"os"
	"sync"
)

var (
	db   *gorm.DB
	once sync.Once
	err  error
)

func InitDB() error {
	sqlConn := fmt.Sprintf("host=%s	port=%s	user=%s	password=%s	dbname=%s sslmode=disable", os.Getenv("PG_HOST"), os.Getenv("PG_PORT"), os.Getenv("PG_USER"), os.Getenv("PG_PASSWORD"), os.Getenv("PG_DB"))

	once.Do(func() {
		db, err = gorm.Open(postgres.Open(sqlConn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})

		if err != nil {
			err = fmt.Errorf("failed to open database connection: %v", err)
			return
		}

		log.Printf("Connected to database %s", os.Getenv("PG_DB"))
	})

	return err
}

func GetDB() *gorm.DB {
	if db == nil {
		panic("db is not initialized")
	}
	return db
}
