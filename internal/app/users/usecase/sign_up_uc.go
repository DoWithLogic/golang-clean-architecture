package usecase

import (
	"context"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/dtos"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
)

// SignUpUseCase orchestrates new user registration (SRP).
// It depends solely on UserExistenceChecker, UserCreator, PasswordHasher, and Clock (ISP + DIP).
type SignUpUseCase struct {
	checker users.UserExistenceChecker
	creator users.UserCreator
	hasher  users.PasswordHasher
	clock   users.Clock
}

func NewSignUpUseCase(
	checker users.UserExistenceChecker,
	creator users.UserCreator,
	hasher users.PasswordHasher,
	clock users.Clock,
) (*SignUpUseCase, error) {
	if err := requireDep("UserExistenceChecker", checker); err != nil {
		return nil, err
	}
	if err := requireDep("UserCreator", creator); err != nil {
		return nil, err
	}
	if err := requireDep("PasswordHasher", hasher); err != nil {
		return nil, err
	}

	return &SignUpUseCase{
		checker: checker,
		creator: creator,
		hasher:  hasher,
		clock:   resolveClock(clock),
	}, nil
}

func (uc *SignUpUseCase) SignUp(ctx context.Context, input dtos.SignUpInput) error {
	if input.Password == "" {
		return entities.ErrEmptyPassword
	}

	user, err := entities.NewUser(
		input.Name,
		input.ContactType,
		input.ContactValue,
		uc.hasher.Hash(input.Password),
		uc.clock.Now(),
	)
	if err != nil {
		return err
	}

	exists, err := uc.checker.IsUserExists(ctx, user.ContactValue)
	if err != nil {
		return err
	}
	if exists {
		return entities.ErrUserAlreadyExists
	}

	return uc.creator.AddUser(ctx, &user)
}
