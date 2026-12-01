package dtos

import "github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"

// UserUpdateInput is the transport-agnostic input model for updating user profile fields.
type UserUpdateInput struct {
	ID           int64
	Name         *string
	ContactType  *entities.ContactType
	ContactValue *string
	BirthDate    *string
	Language     *entities.Language
	Password     *string
}
