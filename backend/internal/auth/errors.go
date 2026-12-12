package auth

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
	ErrTokenInvalid       = errors.New("token invalid")
	ErrAlreadyUsed        = errors.New("token already used")
	ErrThrottled          = errors.New("authentication throttled")
	ErrDuplicate          = errors.New("account identifier already exists")
)
