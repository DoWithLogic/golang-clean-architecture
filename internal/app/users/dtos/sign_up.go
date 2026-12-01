package dtos

import "github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"

// SignUpInput is the transport-agnostic input model for registering a new user.
type SignUpInput struct {
	Name         string
	ContactType  entities.ContactType
	ContactValue string
	Password     string
}
