package v1

import (
	"errors"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/response"
)

// mapDomainError translates domain sentinel errors into HTTP response errors (SRP).
// Keeping this translation in the HTTP delivery layer ensures entities and use cases
// remain completely independent of HTTP status codes.
func mapDomainError(err error) error {
	switch {
	case errors.Is(err, entities.ErrUserNotFound):
		return response.NotFound(err)
	case errors.Is(err, entities.ErrUserAlreadyExists):
		return response.Conflict(err)
	case errors.Is(err, entities.ErrInvalidCredentials):
		return response.Unauthorized(err)
	case errors.Is(err, entities.ErrInvalidUserID),
		errors.Is(err, entities.ErrEmptyName),
		errors.Is(err, entities.ErrEmptyContactValue),
		errors.Is(err, entities.ErrEmptyPassword),
		errors.Is(err, entities.ErrInvalidContactType),
		errors.Is(err, entities.ErrInvalidUserStatus),
		errors.Is(err, entities.ErrInvalidLanguage),
		errors.Is(err, entities.ErrEmptyLookupCriteria):
		return response.BadRequest(err)
	default:
		return response.InternalServerError(err)
	}
}
