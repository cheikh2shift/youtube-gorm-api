package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	db "rest-api-example/database"
	"rest-api-example/models"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

// Define a custom JWT claims struct
type Claims struct {
	UserID uint   `json:"user_id"`
	IP     string `json:"ip"`
	jwt.RegisteredClaims
}

var jwtKey = []byte(os.Getenv("JWT_SECRET_KEY")) // Use environment variable for secret key

// SignUp creates a new user with a hashed password
func SignUp(w http.ResponseWriter, r *http.Request) {
	var signupReq models.SignUpRequest
	if err := json.NewDecoder(r.Body).Decode(&signupReq); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user := models.User{
		Name:     signupReq.Name,
		Email:    signupReq.Email,
		Password: signupReq.Password, // Password will be hashed by the method below
	}

	if err := user.HashPassword(); err != nil {
		http.Error(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}

	if err := db.DB.Create(&user).Error; err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "User created successfully"})
}

// Login authenticates a user and returns a JWT
func Login(w http.ResponseWriter, r *http.Request) {
	var loginCreds struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&loginCreds); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	var user models.User
	if err := db.DB.First(&user, "email = ?", loginCreds.Email).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if err := user.ComparePassword(loginCreds.Password); err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Get client IP, taking proxies into account
	ip := GetClientIP(r)

	// Create JWT claims with user ID and IP address
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &Claims{
		UserID: user.ID,
		IP:     ip,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": tokenString})
}
