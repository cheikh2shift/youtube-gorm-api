package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	db "rest-api-example/database"
	"rest-api-example/handlers"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

func main() {

	// Load environment variables from .env file
	// This will only load if .env exists and is not already set in the environment.
	// In production, you'd typically set these variables directly in the environment.
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, assuming environment variables are set directly.")
	}

	// Read database connection string from environment
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	if dbHost == "" || dbPort == "" || dbUser == "" || dbPassword == "" || dbName == "" {
		log.Fatal("Database environment variables (DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME) must be set.")
	}

	// Construct the PostgreSQL connection string
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	// Connect to the database using the DSN
	db.Connect(dsn)

	// Read application port from environment, default to 7070
	appPort := os.Getenv("APP_PORT")
	if appPort == "" {
		appPort = "7070" // Default port
	}

	router := mux.NewRouter()

	// Authentication Endpoints (Public)
	router.HandleFunc("/signup", handlers.SignUp).Methods("POST")
	router.HandleFunc("/login", handlers.Login).Methods("POST")

	// Protected Endpoints (Requires JWT)
	protectedRouter := router.PathPrefix("/").Subrouter()

	protectedRouter.Use(handlers.AuthMiddleware)

	protectedRouter.HandleFunc("/users", handlers.GetUsersWithPosts).Methods("GET")
	protectedRouter.HandleFunc("/users/{id}", handlers.GetUserWithPosts).Methods("GET")
	protectedRouter.HandleFunc("/posts", handlers.AddPost).Methods("POST")

	protectedRouter.HandleFunc("/sub", handlers.CreateSubscription).Methods("POST")
	protectedRouter.HandleFunc("/sub/{id}", handlers.DeleteSubscription).Methods("DELETE") // 'id' here is the TargetUserID
	protectedRouter.HandleFunc("/sub", handlers.GetMySubscriptions).Methods("GET")         // New Endpoint

	protectedRouter.HandleFunc("/search/users", handlers.SearchUsers).Methods("GET")

	// News Feed Endpoint
	protectedRouter.HandleFunc("/newsfeed", handlers.GetNewsFeed).Methods("GET")

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"}, // Allow all origins
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization", "ngrok-skip-browser-warning"},
	})

	// Wrap the router with the CORS middleware
	handler := c.Handler(router)

	log.Printf("Server listening on :%s", appPort)                       // Use appPort here
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", appPort), handler)) // Use appPort here
}
