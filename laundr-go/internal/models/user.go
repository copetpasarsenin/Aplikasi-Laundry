package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	Name            string         `gorm:"size:255;not null" json:"name"`
	Email           string         `gorm:"size:255;uniqueIndex;not null" json:"email"`
	Password        string         `gorm:"size:255;not null" json:"-"`
	Role            string         `gorm:"size:20;default:user" json:"role"`
	Phone           string         `gorm:"size:20" json:"phone"`
	Address         string         `gorm:"type:text" json:"address"`
	EmailVerifiedAt *time.Time     `json:"email_verified_at"`
	RememberToken   string         `gorm:"size:100" json:"-"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Transactions  []Transaction  `gorm:"foreignKey:UserID" json:"transactions,omitempty"`
	Addresses     []UserAddress  `gorm:"foreignKey:UserID" json:"addresses,omitempty"`
	Reviews       []Review       `gorm:"foreignKey:UserID" json:"reviews,omitempty"`
	Notifications []Notification `gorm:"foreignKey:UserID" json:"notifications,omitempty"`
}

func (u *User) IsAdmin() bool {
	return u.Role == "admin"
}
