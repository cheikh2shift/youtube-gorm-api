package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	db "rest-api-example/database"
	"rest-api-example/models"

	"gorm.io/gorm"
)

const (
	defaultPageSize = 10
	maxPageSize     = 50
)

// NewsFeedPost is a DTO for displaying a post along with the poster's name.
type NewsFeedPost struct {
	ID        uint       `json:"id"`
	Title     string     `json:"title"`
	Content   string     `json:"content"`
	CreatedAt string     `json:"created_at"` // Assuming you want a string representation
	Poster    PosterInfo `json:"poster"`
}

// PosterInfo is a DTO for the poster's details.
type PosterInfo struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

// GetNewsFeed fetches posts from subscribed users.
func GetNewsFeed(w http.ResponseWriter, r *http.Request) {
	subscriberID := r.Context().Value("user_id").(uint) // The authenticated user

	// Get pagination parameters
	pageStr := r.URL.Query().Get("page")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSizeStr := r.URL.Query().Get("limit")
	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > maxPageSize {
		pageSize = defaultPageSize
	}

	offset := (page - 1) * pageSize

	var subscribedUserIDs []uint
	// Find all users the current user is subscribed to
	db.DB.Model(&models.Subscription{}).
		Where("subscriber_id = ?", subscriberID).
		Pluck("target_user_id", &subscribedUserIDs)

	w.Header().Set("Content-Type", "application/json")

	if len(subscribedUserIDs) == 0 {
		json.NewEncoder(w).Encode([]NewsFeedPost{}) // Return empty array of DTO
		return
	}

	var rawPosts []models.Post
	// Fetch posts from these subscribed users, ordered by creation date, with pagination
	// Preload the User to get poster information
	db.DB.Preload("User", func(db *gorm.DB) *gorm.DB {
		return db.Select("id", "name") // Select only ID and Name from User
	}).
		Where("user_id IN (?)", subscribedUserIDs).
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&rawPosts)

	// Transform rawPosts into NewsFeedPost DTOs
	var newsFeed []NewsFeedPost
	for _, post := range rawPosts {
		newsFeed = append(newsFeed, NewsFeedPost{
			ID:        post.ID,
			Title:     post.Title,
			Content:   post.Content,
			CreatedAt: post.CreatedAt.Format(time.RFC3339), // Format time for consistent output
			Poster: PosterInfo{
				ID:   post.User.ID,
				Name: post.User.Name,
			},
		})
	}

	json.NewEncoder(w).Encode(newsFeed)
}
