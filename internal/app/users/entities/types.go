package entities

// ContactType represents the channel used to identify and reach a user.
type ContactType string

const (
	ContactTypeEmail ContactType = "EMAIL"
	ContactTypePhone ContactType = "PHONE"
)

func (c ContactType) IsValid() bool {
	switch c {
	case ContactTypeEmail, ContactTypePhone:
		return true
	default:
		return false
	}
}

// UserStatus represents the lifecycle state of a user account.
type UserStatus string

const (
	UserStatusPending UserStatus = "PENDING"
	UserStatusActive  UserStatus = "ACTIVE"
	UserStatusReject  UserStatus = "REJECT"
	UserStatusBanned  UserStatus = "CLOSED"
)

func (s UserStatus) IsValid() bool {
	switch s {
	case UserStatusPending, UserStatusActive, UserStatusReject, UserStatusBanned:
		return true
	default:
		return false
	}
}

// Language represents a user's preferred locale.
type Language string

const (
	LanguageEN Language = "EN"
	LanguageID Language = "ID"
)

func (l Language) IsValid() bool {
	switch l {
	case LanguageEN, LanguageID:
		return true
	default:
		return false
	}
}
