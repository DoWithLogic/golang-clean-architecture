package users

import (
	"context"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/dtos"
)

// Role-sized use-case ports follow ISP so delivery adapters depend only on the
// specific application actions they expose.

type Authenticator interface {
	Login(ctx context.Context, input dtos.UserLoginInput) (dtos.UserLoginOutput, error)
}

type Registrar interface {
	SignUp(ctx context.Context, input dtos.SignUpInput) error
}

type UserDetailFinder interface {
	UserDetail(ctx context.Context, query dtos.UserDetailQuery) (dtos.UserOutput, error)
}

type UserProfileUpdater interface {
	UserUpdate(ctx context.Context, input dtos.UserUpdateInput) error
}

type UserStatusTransitioner interface {
	TransitionUserStatus(ctx context.Context, input dtos.TransitionUserStatusInput) error
}

// Usecase composes all user application actions.
type Usecase interface {
	Authenticator
	Registrar
	UserDetailFinder
	UserProfileUpdater
	UserStatusTransitioner
}
