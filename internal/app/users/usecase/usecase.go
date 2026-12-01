package usecase

import (
	"errors"
	"time"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users"
)

const defaultTokenTTL = 60 * time.Minute

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

func resolveClock(c users.Clock) users.Clock {
	if c == nil {
		return systemClock{}
	}
	return c
}

func resolveTokenTTL(ttl time.Duration) time.Duration {
	if ttl <= 0 {
		return defaultTokenTTL
	}
	return ttl
}

// Dependencies holds the narrow ports needed to assemble the full users Usecase suite.
// Each individual use case receives only the exact subset of ports it requires (ISP).
type Dependencies struct {
	UserReader           users.UserReader
	UserExistenceChecker users.UserExistenceChecker
	UserCreator          users.UserCreator
	UserUpdater          users.UserUpdater
	TransactionManager   users.TransactionManager
	PasswordHasher       users.PasswordHasher
	TokenGenerator       users.TokenGenerator
	Clock                users.Clock
	TokenTTL             time.Duration
}

// NewDependenciesFromRepository is a convenience helper for composition roots where
// a single storage adapter implements all user persistence ports.
func NewDependenciesFromRepository(
	repo users.Repository,
	hasher users.PasswordHasher,
	tokenGenerator users.TokenGenerator,
	tokenTTL time.Duration,
) Dependencies {
	return Dependencies{
		UserReader:           repo,
		UserExistenceChecker: repo,
		UserCreator:          repo,
		UserUpdater:          repo,
		TransactionManager:   repo,
		PasswordHasher:       hasher,
		TokenGenerator:       tokenGenerator,
		TokenTTL:             tokenTTL,
	}
}

type compositeUseCase struct {
	users.Authenticator
	users.Registrar
	users.UserDetailFinder
	users.UserProfileUpdater
	users.UserStatusTransitioner
}

// NewUseCase constructs all five focused use cases and composes them into users.Usecase.
func NewUseCase(d Dependencies) (users.Usecase, error) {
	loginUC, err := NewLoginUseCase(d.UserReader, d.PasswordHasher, d.TokenGenerator, d.Clock, d.TokenTTL)
	if err != nil {
		return nil, err
	}

	signUpUC, err := NewSignUpUseCase(d.UserExistenceChecker, d.UserCreator, d.PasswordHasher, d.Clock)
	if err != nil {
		return nil, err
	}

	detailUC, err := NewUserDetailUseCase(d.UserReader)
	if err != nil {
		return nil, err
	}

	updateUC, err := NewUserUpdateUseCase(
		d.UserReader,
		d.UserExistenceChecker,
		d.UserUpdater,
		d.TransactionManager,
		d.PasswordHasher,
		d.Clock,
	)
	if err != nil {
		return nil, err
	}

	transitionUC, err := NewTransitionUserStatusUseCase(d.UserReader, d.UserUpdater, d.Clock)
	if err != nil {
		return nil, err
	}

	return &compositeUseCase{
		Authenticator:          loginUC,
		Registrar:              signUpUC,
		UserDetailFinder:       detailUC,
		UserProfileUpdater:     updateUC,
		UserStatusTransitioner: transitionUC,
	}, nil
}

func requireDep(name string, dep any) error {
	if dep == nil {
		return errors.New("missing required dependency: " + name)
	}
	return nil
}
