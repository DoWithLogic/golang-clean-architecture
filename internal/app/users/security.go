package users

import (
	"time"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
)

// PasswordHasher abstracts password digesting so use cases never depend on
// concrete cryptographic packages (DIP + OCP).
type PasswordHasher interface {
	Hash(plain string) string
}

// TokenClaims carries transport-agnostic identity data required to mint an access token.
type TokenClaims struct {
	UserID       int64
	ContactType  entities.ContactType
	ContactValue string
	ExpiresAt    time.Time
}

// TokenGenerator abstracts access token creation (e.g. JWT, PASETO) so use cases
// never depend on a concrete token library or Redis blacklist store (DIP + OCP).
type TokenGenerator interface {
	GenerateAccessToken(claims TokenClaims) (string, error)
}

// Clock abstracts wall-clock time for deterministic business logic and fast unit tests (DIP).
type Clock interface {
	Now() time.Time
}
