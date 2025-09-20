package db

import (
	"log"
	"rest-api-example/models" // Adjust the import path

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"fmt"
)

var DB *gorm.DB

func Connect() {
	dsn := "host=localhost port=5435 user=admin password=secret dbname=gorest sslmode=disable"
	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	fmt.Println("Database connection successfully opened!")

	// Auto-migrate the database tables
	DB.AutoMigrate(&models.User{}, &models.Post{}, &models.Subscription{})
}
