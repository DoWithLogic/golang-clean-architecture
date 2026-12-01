package dtos

import "github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"

// TransitionUserStatusInput is the transport-agnostic input model for changing a user's lifecycle status.
type TransitionUserStatusInput struct {
	ID     int64
	Status entities.UserStatus
}
