package entities

import "errors"

// Domain sentinel errors keep business failure semantics independent from
// HTTP status codes, SQL drivers, and other outer-layer details.
var (
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid password")

	ErrInvalidUserID       = errors.New("invalid user id")
	ErrEmptyName           = errors.New("name is required")
	ErrEmptyContactValue   = errors.New("contact value is required")
	ErrEmptyPassword       = errors.New("password is required")
	ErrInvalidContactType  = errors.New("invalid contact type")
	ErrInvalidUserStatus   = errors.New("invalid user status")
	ErrInvalidLanguage     = errors.New("invalid language")
	ErrEmptyLookupCriteria = errors.New("user lookup criteria is required")
)
