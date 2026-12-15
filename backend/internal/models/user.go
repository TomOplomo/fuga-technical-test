package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Roles. The restaurant manager and the chef do the same job in the flow
// (interview, trial, debrief), so they share one role.
const (
	RoleHR      = "hr"
	RoleManager = "manager"
)

// IsValidRole reports whether role is one of the known roles.
func IsValidRole(role string) bool {
	return role == RoleHR || role == RoleManager
}

// User is a demo account. There is no password: the app logs in "as HR" or
// "as manager" with one click (shortcut: demo login, replace with SSO before real use).
//
// The model has no JSON tags: handlers always answer with a DTO (handler/http/dto.go).
type User struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name      string    `gorm:"size:100;not null"`
	Role      string    `gorm:"size:20;not null;index"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// BeforeCreate assigns a random UUID when none is set.
func (u *User) BeforeCreate(_ *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}
