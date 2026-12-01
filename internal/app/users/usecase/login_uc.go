package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/dtos"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
)

// LoginUseCase orchestrates user authentication (SRP).
// It depends solely on UserReader, PasswordHasher, TokenGenerator, and Clock (ISP + DIP).
type LoginUseCase struct {
	reader   users.UserReader
	hasher   users.PasswordHasher
	tokens   users.TokenGenerator
	clock    users.Clock
	tokenTTL time.Duration
}

func NewLoginUseCase(
	reader users.UserReader,
	hasher users.PasswordHasher,
	tokens users.TokenGenerator,
	clock users.Clock,
	tokenTTL time.Duration,
) (*LoginUseCase, error) {
	if err := requireDep("UserReader", reader); err != nil {
		return nil, err
	}
	if err := requireDep("PasswordHasher", hasher); err != nil {
		return nil, err
	}
	if err := requireDep("TokenGenerator", tokens); err != nil {
		return nil, err
	}

	return &LoginUseCase{
		reader:   reader,
		hasher:   hasher,
		tokens:   tokens,
		clock:    resolveClock(clock),
		tokenTTL: resolveTokenTTL(tokenTTL),
	}, nil
}

func (uc *LoginUseCase) Login(ctx context.Context, input dtos.UserLoginInput) (dtos.UserLoginOutput, error) {
	if strings.TrimSpace(input.ContactValue) == "" {
		return dtos.UserLoginOutput{}, entities.ErrEmptyContactValue
	}
	if input.Password == "" {
		return dtos.UserLoginOutput{}, entities.ErrEmptyPassword
	}

	userData, err := uc.reader.UserDetail(ctx, entities.WithContactValue(input.ContactValue))
	if err != nil {
		return dtos.UserLoginOutput{}, err
	}

	if !userData.IsPasswordValid(uc.hasher.Hash(input.Password)) {
		return dtos.UserLoginOutput{}, entities.ErrInvalidCredentials
	}

	expiresAt := uc.clock.Now().Add(uc.tokenTTL)
	token, err := uc.tokens.GenerateAccessToken(users.TokenClaims{
		UserID:       userData.ID,
		ContactType:  userData.ContactType,
		ContactValue: userData.ContactValue,
		ExpiresAt:    expiresAt,
	})
	if err != nil {
		return dtos.UserLoginOutput{}, err
	}

	return dtos.UserLoginOutput{
		AccessToken: token,
		ExpiredAt:   int64(uc.tokenTTL.Seconds()),
	}, nil
}
