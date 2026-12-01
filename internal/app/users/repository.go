package users

import (
	"context"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
)

// Role-sized persistence ports follow the Interface Segregation Principle (ISP)
// and Dependency Inversion Principle (DIP): each use case depends only on the
// exact persistence capability it needs, with zero database/sql or ORM leakage.

// UserReader retrieves a user matching the given filter options.
// Implementations must return entities.ErrUserNotFound when no matching record exists (LSP).
type UserReader interface {
	UserDetail(ctx context.Context, opts ...entities.UserDetailOption) (entities.User, error)
}

// UserExistenceChecker checks whether a user with the given contact value already exists.
type UserExistenceChecker interface {
	IsUserExists(ctx context.Context, contactValue string) (bool, error)
}

// UserCreator persists a newly constructed User entity.
type UserCreator interface {
	AddUser(ctx context.Context, user *entities.User) error
}

// UserUpdater applies partial updates to an existing user record.
type UserUpdater interface {
	UpdateUser(ctx context.Context, changes *entities.UserChanges) error
}

// TransactionManager executes a callback inside an atomic persistence transaction
// without exposing SQL-driver types (*sql.TxOptions) to inner layers.
type TransactionManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

// Repository composes all user persistence ports for convenience at the composition root
// and for repositories that implement the full user storage contract.
type Repository interface {
	UserReader
	UserExistenceChecker
	UserCreator
	UserUpdater
	TransactionManager
}
