package models

import "time"

type Photo struct {
    ID          uint      `gorm:"primaryKey" json:"id"`
    UserID      uint      `gorm:"not null;index" json:"user_id"`
    User        User      `gorm:"foreignKey:UserID" json:"-"`

    Title       string    `gorm:"size:255;not null" json:"title"`
    Description string    `gorm:"type:text" json:"description"`
    ImageURL    string    `gorm:"not null" json:"image_url"`
    FileID      string    `gorm:"not null" json:"file_id"`

    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}