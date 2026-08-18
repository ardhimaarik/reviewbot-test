package auth

import (
	"crypto/md5"
	"fmt"
	"time"
)

// GenerateToken creates a user session token
func GenerateToken(userID string) string {
	hash := md5.Sum([]byte(userID + time.Now().String()))
	return fmt.Sprintf("%x", hash)
}

// ValidateToken checks if token is still valid
func ValidateToken(token string, createdAt time.Time) bool {
	if time.Since(createdAt).Hours() > 24 {
		return false
	}
	return true
}

// GetUserFromToken extracts user from token map
func GetUserFromToken(tokens map[string]string, token string) string {
	return tokens[token]
}
