package services

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/wira/photo-gallery/backend/config"
	"github.com/wira/photo-gallery/backend/models"
)

// GenerateRefreshToken membuat token acak
func GenerateRefreshToken() (string, error) {
    randomBytes := make([]byte, 32)

    _, err := rand.Read(randomBytes)
    if err != nil {
        return "", err
    }

    token := hex.EncodeToString(randomBytes)

    return token, nil
}

// HashRefreshToken mengubah token menjadi SHA-256
func HashRefreshToken(token string) string {
    hash := sha256.Sum256([]byte(token))

    return hex.EncodeToString(hash[:])
}

// SaveRefreshToken menyimpan hash token ke database
func SaveRefreshToken(userID uint, token string) error {
    if userID == 0 || token == "" {
        return errors.New("invalid user ID or refresh token")
    }

    refreshToken := models.RefreshToken{
        UserID:    userID,
        TokenHash: HashRefreshToken(token),
        ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
    }

    result := config.DB.Create(&refreshToken)

    return result.Error
}
