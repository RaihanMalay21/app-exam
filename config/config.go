package config

import (
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/RaihanMalay21/server-app-exam-system/domain"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type Config struct {
	DB_PSQL *gorm.DB
}

func ConstructorConfig() *Config {
	return &Config{}
}

func (c *Config) ConnectionDB() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file", err)
	}

	userDB := os.Getenv("DB_USER")
	passwordDB := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	nameDB := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta", host, userDB, passwordDB, nameDB, port)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   "",
			SingularTable: true,
		},
		PrepareStmt: true,
	})

	if err != nil {
		log.Fatal("Failed to connected database", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Failed to connected database", err)
	}

	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(25)
	sqlDB.SetConnMaxLifetime(10 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	models := []interface{}{
		&domain.Lecturer{},
		&domain.Exam{},
		&domain.Question{},
		&domain.Choice{},
		&domain.Student{},
		&domain.Grade{},
	}

	var wg sync.WaitGroup
	wg.Add(len(models))

	for _, model := range models {
		go func(m interface{}) {
			defer wg.Done()
			if err := db.Debug().AutoMigrate(m); err != nil {
				if !strings.Contains(err.Error(), "already exists") {
					fmt.Println("Migration failed", err, true)
				}
			}
		}(model)
	}

	wg.Wait()

	c.DB_PSQL = db
}
