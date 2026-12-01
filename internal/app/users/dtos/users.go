package dtos

import (
	"time"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
)

// UserOutput is the transport-agnostic representation of a user crossing the use-case boundary.
type UserOutput struct {
	ID           int64
	Name         string
	ContactType  entities.ContactType
	ContactValue string
	BirthDate    *string
	Language     *entities.Language
	Password     string
	Status       entities.UserStatus
	CreatedAt    time.Time
	UpdatedAt    *time.Time
}
