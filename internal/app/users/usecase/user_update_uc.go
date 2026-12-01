package usecase

import (
	"context"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/dtos"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
)

// UserUpdateUseCase orchestrates atomic partial updates to a user's profile (SRP).
type UserUpdateUseCase struct {
	reader  users.UserReader
	checker users.UserExistenceChecker
	updater users.UserUpdater
	tx      users.TransactionManager
	hasher  users.PasswordHasher
	clock   users.Clock
}

func NewUserUpdateUseCase(
	reader users.UserReader,
	checker users.UserExistenceChecker,
	updater users.UserUpdater,
	tx users.TransactionManager,
	hasher users.PasswordHasher,
	clock users.Clock,
) (*UserUpdateUseCase, error) {
	if err := requireDep("UserReader", reader); err != nil {
		return nil, err
	}
	if err := requireDep("UserExistenceChecker", checker); err != nil {
		return nil, err
	}
	if err := requireDep("UserUpdater", updater); err != nil {
		return nil, err
	}
	if err := requireDep("TransactionManager", tx); err != nil {
		return nil, err
	}
	if err := requireDep("PasswordHasher", hasher); err != nil {
		return nil, err
	}

	return &UserUpdateUseCase{
		reader:  reader,
		checker: checker,
		updater: updater,
		tx:      tx,
		hasher:  hasher,
		clock:   resolveClock(clock),
	}, nil
}

func (uc *UserUpdateUseCase) UserUpdate(ctx context.Context, input dtos.UserUpdateInput) error {
	if input.ID <= 0 {
		return entities.ErrInvalidUserID
	}

	user, err := uc.reader.UserDetail(ctx, entities.WithID(input.ID))
	if err != nil {
		return err
	}

	if input.ContactValue != nil {
		exists, err := uc.checker.IsUserExists(ctx, *input.ContactValue)
		if err != nil {
			return err
		}
		if exists {
			return entities.ErrUserAlreadyExists
		}
	}

	var encryptedPassword *string
	if input.Password != nil {
		if *input.Password == "" {
			return entities.ErrEmptyPassword
		}
		hashed := uc.hasher.Hash(*input.Password)
		encryptedPassword = &hashed
	}

	changes, err := user.ApplyChanges(entities.UserChanges{
		ID:           input.ID,
		Name:         input.Name,
		ContactType:  input.ContactType,
		ContactValue: input.ContactValue,
		BirthDate:    input.BirthDate,
		Language:     input.Language,
		Password:     encryptedPassword,
	}, uc.clock.Now())
	if err != nil {
		return err
	}

	return uc.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		return uc.updater.UpdateUser(txCtx, &changes)
	})
}
