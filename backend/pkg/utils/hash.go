package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword takes a plaintext password and returns a bcrypt hash.
// The bcrypt cost can be controlled with the BCRYPT_COST environment variable.
// If BCRYPT_COST is not set or invalid, bcrypt.DefaultCost is used.
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", fmt.Errorf("password cannot be empty")
	}

	cost := bcrypt.DefaultCost
	if v := os.Getenv("BCRYPT_COST"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed >= bcrypt.MinCost && parsed <= 31 {
			cost = parsed
		}
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}

	return string(hashed), nil
}

// CheckPasswordHash compares a plaintext password against a bcrypt hash.
// It returns true when the password matches the hash.
func CheckPasswordHash(password, hash string) bool {
	if password == "" || hash == "" {
		return false
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateToken returns a cryptographically secure random token encoded as hex.
// Token length (in bytes) can be controlled via TOKEN_BYTES env var (default: 32).
func GenerateToken() (string, error) {
	numBytes := 32
	if v := os.Getenv("TOKEN_BYTES"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			numBytes = parsed
		}
	}

	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	return hex.EncodeToString(b), nil
}
