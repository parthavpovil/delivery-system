package models

import (
	"time"
	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `json:"name"`
	Email     string         `gorm:"uniqueIndex" json:"email"`
	Password  string         `json:"password"`
	Role      string         `json:"role" gorm:"default:customer"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type Order struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	CustomerID  uint           `json:"customer_id"`
	Item        string         `json:"item"`
	Status      string         `json:"status" gorm:"default:created"`
	Cancelled   bool           `json:"cancelled" gorm:"default:false"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}
