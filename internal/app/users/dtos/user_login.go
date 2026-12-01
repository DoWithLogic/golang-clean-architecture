package dtos

import "github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"

// UserLoginInput is the transport-agnostic input model for authenticating a user.
type UserLoginInput struct {
	ContactType  entities.ContactType
	ContactValue string
	Password     string
}

// UserLoginOutput is the transport-agnostic output model returned after authentication.
type UserLoginOutput struct {
	AccessToken string
	ExpiredAt   int64
}
