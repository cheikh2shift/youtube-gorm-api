package main

import (
	"log"
	"net/http"
	db "rest-api-example/database"
	"rest-api-example/handlers"

	"github.com/gorilla/mux"
)

func main() {
	db.Connect()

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

	// News Feed Endpoint
	protectedRouter.HandleFunc("/newsfeed", handlers.GetNewsFeed).Methods("GET")

	log.Println("Server listening on :7070")
	log.Fatal(http.ListenAndServe(":7070", router))
}
