package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	db "rest-api-example/database"
	"rest-api-example/models"
)

// SearchUserInfo is a DTO for public user information in search results.
type SearchUserInfo struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// UserSearchResult is a DTO that includes public user info and following status.
type UserSearchResult struct {
	SearchUserInfo
	IsFollowing bool `json:"is_following"`
}

// SearchUsers allows authenticated users to search for other users by name or email.
// It also indicates if the requesting user is following the found user.
func SearchUsers(w http.ResponseWriter, r *http.Request) {
	requestingUserID := r.Context().Value("user_id").(uint)

	query := r.URL.Query().Get("q")
	//	if query == "" {
	//		http.Error(w, "Query parameter 'q' is required", http.StatusBadRequest)
	//		return
	//	}

	// Get pagination parameters
	pageStr := r.URL.Query().Get("page")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSizeStr := r.URL.Query().Get("limit")
	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > maxPageSize { // Reuse maxPageSize from newsfeed if applicable
		pageSize = defaultPageSize // Reuse defaultPageSize
	}
	if defaultPageSize == 0 { // Ensure defaultPageSize is defined, if not, set it
		pageSize = 10
	}

	if maxPageSize == 0 {
		maxPageSize = 50
	}

	offset := (page - 1) * pageSize

	// Prepare the search query
	searchQuery := "%" + strings.ToLower(query) + "%"

	var foundUsers []models.User
	// Exclude the user performing the query, search case-insensitively by name or email
	db.DB.Select("id", "name", "email").
		Where("id != ? AND (LOWER(name) LIKE ? OR LOWER(email) LIKE ?)",
			requestingUserID, searchQuery, searchQuery).
		Limit(pageSize).
		Offset(offset).
		Find(&foundUsers)

	if len(foundUsers) == 0 {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]UserSearchResult{}) // Return empty array
		return
	}

	// Get IDs of users the requesting user is already following
	var followingUserIDs []uint
	db.DB.Model(&models.Subscription{}).
		Where("subscriber_id = ? AND target_user_id IN (?)", requestingUserID, getIDs(foundUsers)).
		Pluck("target_user_id", &followingUserIDs)

	followingMap := make(map[uint]bool)
	for _, id := range followingUserIDs {
		followingMap[id] = true
	}

	// Build the DTOs
	var results []UserSearchResult
	for _, user := range foundUsers {
		results = append(results, UserSearchResult{
			SearchUserInfo: SearchUserInfo{
				ID:    user.ID,
				Name:  user.Name,
				Email: user.Email,
			},
			IsFollowing: followingMap[user.ID],
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

// Helper function to extract IDs from a slice of User models
func getIDs(users []models.User) []uint {
	ids := make([]uint, len(users))
	for i, user := range users {
		ids[i] = user.ID
	}
	return ids
}
