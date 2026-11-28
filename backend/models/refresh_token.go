
package models

import "time"

type RefreshToken struct {
    ID        uint       `gorm:"primaryKey" json:"id"`
    UserID    uint       `gorm:"not null;index" json:"user_id"`
    TokenHash string     `gorm:"size:64;uniqueIndex;not null" json:"-"`
    ExpiresAt time.Time  `gorm:"not null;index" json:"expires_at"`
    RevokedAt *time.Time `json:"-"`
    CreatedAt time.Time  `json:"created_at"`

    User User `gorm:"foreignKey:UserID" json:"-"`
}
