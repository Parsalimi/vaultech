package auth

import (
	"errors"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidPassword = errors.New("invalid password")

var commonPasswords = map[string]struct{}{
	"password": {}, "password123": {}, "123456789": {}, "12345678": {}, "qwerty123": {},
	"letmein": {}, "iloveyou": {}, "welcome123": {}, "admin123": {},
}

func ValidatePassword(password, username, email string, cfg SecurityConfig) error {
	length := utf8.RuneCountInString(password)
	if length < cfg.MinPasswordLength || length > cfg.MaxPasswordLength {
		return ErrInvalidPassword
	}
	normalized := strings.ToLower(strings.TrimSpace(password))
	if _, blocked := commonPasswords[normalized]; blocked {
		return ErrInvalidPassword
	}
	if normalized == NormalizeIdentifier(username) || normalized == NormalizeIdentifier(email) {
		return ErrInvalidPassword
	}
	return nil
}

func HashPassword(password string, cfg SecurityConfig) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), cfg.BcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func ComparePassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func NormalizeIdentifier(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
