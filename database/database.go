package db

import (
	"fmt"
	"log"
	"rest-api-example/models" // Ensure all models are imported for AutoMigrate

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

// Connect initializes the database connection using the provided DSN.
func Connect(dsn string) {
	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	fmt.Println("Database connection established!")

	// AutoMigrate all models here
	err = DB.AutoMigrate(
		&models.User{},
		&models.Post{},
		&models.Subscription{},
	)
	if err != nil {
		log.Fatalf("Failed to auto migrate database: %v", err)
	}
	fmt.Println("Database migrations completed!")
}
