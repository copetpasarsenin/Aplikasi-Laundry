package models

import (
	"time"
)

type Review struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	TransactionID uint      `gorm:"not null" json:"transaction_id"`
	UserID        uint      `gorm:"not null" json:"user_id"`
	Rating        int       `gorm:"not null" json:"rating"` // 1-5
	Comment       string    `gorm:"type:text" json:"comment"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	// Relationships
	Transaction *Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
	User        *User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
