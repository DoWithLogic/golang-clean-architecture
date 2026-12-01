package entities

import (
	"strings"
	"time"
)

// UserChanges represents a persistence-agnostic partial update to a User.
// Persistence tags (e.g. GORM column annotations) belong strictly in the repository layer.
type UserChanges struct {
	ID           int64
	Name         *string
	ContactType  *ContactType
	ContactValue *string
	BirthDate    *string
	Language     *Language
	Password     *string
	Status       *UserStatus
	UpdatedAt    time.Time
}

// Validate checks domain invariants for any non-nil fields in the update payload.
func (c UserChanges) Validate() error {
	if c.Name != nil && strings.TrimSpace(*c.Name) == "" {
		return ErrEmptyName
	}

	if c.ContactType != nil && !c.ContactType.IsValid() {
		return ErrInvalidContactType
	}

	if c.ContactValue != nil && strings.TrimSpace(*c.ContactValue) == "" {
		return ErrEmptyContactValue
	}

	if c.Language != nil && !c.Language.IsValid() {
		return ErrInvalidLanguage
	}

	if c.Password != nil && *c.Password == "" {
		return ErrEmptyPassword
	}

	if c.Status != nil && !c.Status.IsValid() {
		return ErrInvalidUserStatus
	}

	return nil
}
