package models

import "gorm.io/gorm"

type Subscription struct {
	gorm.Model
	SubscriberID uint `gorm:"uniqueIndex:idx_subscriber_target" json:"subscriber_id"`  // User who is subscribing
	TargetUserID uint `gorm:"uniqueIndex:idx_subscriber_target" json:"target_user_id"` // User being subscribed to
}
