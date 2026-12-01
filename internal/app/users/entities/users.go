package entities

import (
	"crypto/subtle"
	"strings"
	"time"
)

// User is the core domain entity representing a registered user.
// It has zero dependencies on databases, ORMs, HTTP frameworks, or JWT libraries.
type User struct {
	ID           int64
	Name         string
	ContactType  ContactType
	ContactValue string
	BirthDate    *string
	Language     *Language
	Password     string
	Status       UserStatus
	CreatedAt    time.Time
	UpdatedAt    *time.Time
}

// NewUser constructs a valid User entity in its initial PENDING state.
func NewUser(
	name string,
	contactType ContactType,
	contactValue string,
	passwordHash string,
	now time.Time,
) (User, error) {
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		return User{}, ErrEmptyName
	}

	if !contactType.IsValid() {
		return User{}, ErrInvalidContactType
	}

	trimmedContact := strings.TrimSpace(contactValue)
	if trimmedContact == "" {
		return User{}, ErrEmptyContactValue
	}

	if passwordHash == "" {
		return User{}, ErrEmptyPassword
	}

	return User{
		Name:         trimmedName,
		ContactType:  contactType,
		ContactValue: trimmedContact,
		Password:     passwordHash,
		Status:       UserStatusPending,
		CreatedAt:    now,
	}, nil
}

// IsPasswordValid compares the stored password digest with the provided digest
// in constant time to avoid timing side-channel leaks.
func (u User) IsPasswordValid(hashedPassword string) bool {
	if u.Password == "" || hashedPassword == "" {
		return false
	}

	return subtle.ConstantTimeCompare([]byte(u.Password), []byte(hashedPassword)) == 1
}

// TransitionStatus validates and applies a status change to the user entity.
func (u *User) TransitionStatus(target UserStatus, now time.Time) (UserChanges, error) {
	if u.ID <= 0 {
		return UserChanges{}, ErrInvalidUserID
	}

	if !target.IsValid() {
		return UserChanges{}, ErrInvalidUserStatus
	}

	u.Status = target
	u.UpdatedAt = &now

	return UserChanges{
		ID:        u.ID,
		Status:    &target,
		UpdatedAt: now,
	}, nil
}

// ApplyChanges validates and applies partial profile updates to the user entity.
func (u *User) ApplyChanges(changes UserChanges, now time.Time) (UserChanges, error) {
	if u.ID <= 0 {
		return UserChanges{}, ErrInvalidUserID
	}

	if err := changes.Validate(); err != nil {
		return UserChanges{}, err
	}

	changes.ID = u.ID
	changes.UpdatedAt = now

	if changes.Name != nil {
		u.Name = *changes.Name
	}
	if changes.ContactType != nil {
		u.ContactType = *changes.ContactType
	}
	if changes.ContactValue != nil {
		u.ContactValue = *changes.ContactValue
	}
	if changes.BirthDate != nil {
		u.BirthDate = changes.BirthDate
	}
	if changes.Language != nil {
		u.Language = changes.Language
	}
	if changes.Password != nil {
		u.Password = *changes.Password
	}
	if changes.Status != nil {
		u.Status = *changes.Status
	}
	u.UpdatedAt = &now

	return changes, nil
}
