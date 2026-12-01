package usecase

import (
	"context"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/dtos"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
)

// UserDetailUseCase orchestrates fetching a single user by query criteria (SRP).
// It depends solely on UserReader (ISP + DIP).
type UserDetailUseCase struct {
	reader users.UserReader
}

func NewUserDetailUseCase(reader users.UserReader) (*UserDetailUseCase, error) {
	if err := requireDep("UserReader", reader); err != nil {
		return nil, err
	}

	return &UserDetailUseCase{reader: reader}, nil
}

func (uc *UserDetailUseCase) UserDetail(ctx context.Context, query dtos.UserDetailQuery) (dtos.UserOutput, error) {
	if query == nil {
		return dtos.UserOutput{}, entities.ErrEmptyLookupCriteria
	}

	opt := query.ToFilterOption()
	if opt == nil || entities.NewUserFilter(opt).IsEmpty() {
		return dtos.UserOutput{}, entities.ErrEmptyLookupCriteria
	}

	userDetail, err := uc.reader.UserDetail(ctx, opt)
	if err != nil {
		return dtos.UserOutput{}, err
	}

	return dtos.ToUserOutput(userDetail), nil
}
