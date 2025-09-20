package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	db "rest-api-example/database"
	"rest-api-example/models"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

// SubscribedUserInfo is a DTO for displaying information about a user being subscribed to.
type SubscribedUserInfo struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"` // You might want to include email or other public info
}

// CreateSubscription allows a user to subscribe to another user.
func CreateSubscription(w http.ResponseWriter, r *http.Request) {
	subscriberID := r.Context().Value("user_id").(uint) // The authenticated user

	var reqBody struct {
		TargetUserID uint `json:"target_user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if subscriberID == reqBody.TargetUserID {
		http.Error(w, "Cannot subscribe to yourself", http.StatusBadRequest)
		return
	}

	subscription := models.Subscription{
		SubscriberID: subscriberID,
		TargetUserID: reqBody.TargetUserID,
	}

	if err := db.DB.Create(&subscription).Error; err != nil {
		// Handle unique constraint error if already subscribed
		if err == gorm.ErrDuplicatedKey {
			http.Error(w, "Already subscribed to this user", http.StatusConflict)
			return
		}

		http.Error(w, "Failed to create subscription", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]string{"message": "Subscription created successfully"})
}

// DeleteSubscription allows a user to unsubscribe from another user.
func DeleteSubscription(w http.ResponseWriter, r *http.Request) {
	subscriberID := r.Context().Value("user_id").(uint) // The authenticated user

	vars := mux.Vars(r)
	targetUserIDStr := vars["id"] // ID of the user to unsubscribe from

	targetUserID, err := strconv.ParseUint(targetUserIDStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid target user ID", http.StatusBadRequest)
		return
	}

	result := db.DB.Unscoped().Where("subscriber_id = ? AND target_user_id = ?", subscriberID, uint(targetUserID)).Delete(&models.Subscription{})

	if result.Error != nil {
		http.Error(w, "Failed to delete subscription", http.StatusInternalServerError)
		return
	}

	if result.RowsAffected == 0 {
		http.Error(w, "Subscription not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]string{"message": "Subscription deleted successfully"})
}

// GetMySubscriptions lists all users that the authenticated user is subscribed to.
func GetMySubscriptions(w http.ResponseWriter, r *http.Request) {
	subscriberID := r.Context().Value("user_id").(uint) // The authenticated user

	var subscriptions []models.Subscription
	// Fetch all subscriptions where the current user is the subscriber
	db.DB.Where("subscriber_id = ?", subscriberID).Find(&subscriptions)

	if len(subscriptions) == 0 {
		json.NewEncoder(w).Encode([]SubscribedUserInfo{}) // Return empty array if no subscriptions
		return
	}

	var targetUserIDs []uint
	for _, sub := range subscriptions {
		targetUserIDs = append(targetUserIDs, sub.TargetUserID)
	}

	var targetUsers []models.User
	// Fetch details of the target users (the ones being subscribed to)
	// Select only necessary fields to avoid exposing sensitive info like password
	db.DB.Select("id", "name", "email").Where("id IN (?)", targetUserIDs).Find(&targetUsers)

	// Map to DTOs
	var subscribedUsersInfo []SubscribedUserInfo
	for _, user := range targetUsers {
		subscribedUsersInfo = append(subscribedUsersInfo, SubscribedUserInfo{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subscribedUsersInfo)
}
