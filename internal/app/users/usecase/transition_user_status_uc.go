package usecase

import (
	"context"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/dtos"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
)

// TransitionUserStatusUseCase orchestrates user lifecycle status transitions (SRP).
// It depends solely on UserReader, UserUpdater, and Clock (ISP + DIP).
type TransitionUserStatusUseCase struct {
	reader  users.UserReader
	updater users.UserUpdater
	clock   users.Clock
}

func NewTransitionUserStatusUseCase(
	reader users.UserReader,
	updater users.UserUpdater,
	clock users.Clock,
) (*TransitionUserStatusUseCase, error) {
	if err := requireDep("UserReader", reader); err != nil {
		return nil, err
	}
	if err := requireDep("UserUpdater", updater); err != nil {
		return nil, err
	}

	return &TransitionUserStatusUseCase{
		reader:  reader,
		updater: updater,
		clock:   resolveClock(clock),
	}, nil
}

func (uc *TransitionUserStatusUseCase) TransitionUserStatus(
	ctx context.Context,
	input dtos.TransitionUserStatusInput,
) error {
	if input.ID <= 0 {
		return entities.ErrInvalidUserID
	}

	user, err := uc.reader.UserDetail(ctx, entities.WithID(input.ID))
	if err != nil {
		return err
	}

	changes, err := user.TransitionStatus(input.Status, uc.clock.Now())
	if err != nil {
		return err
	}

	return uc.updater.UpdateUser(ctx, &changes)
}
