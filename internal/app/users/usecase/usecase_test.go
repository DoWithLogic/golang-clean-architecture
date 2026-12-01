package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/dtos"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/usecase"
	mocks "github.com/DoWithLogic/golang-clean-architecture/mocks/users"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type fixedClock struct {
	now time.Time
}

func (c fixedClock) Now() time.Time { return c.now }

func strPtr(s string) *string { return &s }

func TestNewUseCase_ValidatesRequiredDependencies(t *testing.T) {
	_, err := usecase.NewUseCase(usecase.Dependencies{})
	require.Error(t, err)
}

func TestSignUpUseCase(t *testing.T) {
	now := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)

	t.Run("creates user with hashed password and pending status", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		checker := mocks.NewMockUserExistenceChecker(ctrl)
		creator := mocks.NewMockUserCreator(ctrl)
		hasher := mocks.NewMockPasswordHasher(ctrl)

		uc, err := usecase.NewSignUpUseCase(checker, creator, hasher, fixedClock{now: now})
		require.NoError(t, err)

		hasher.EXPECT().Hash("plain-secret").Return("hashed-secret")
		checker.EXPECT().IsUserExists(gomock.Any(), "alice@example.com").Return(false, nil)
		creator.EXPECT().AddUser(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, u *entities.User) error {
			require.Equal(t, "Alice", u.Name)
			require.Equal(t, entities.ContactTypeEmail, u.ContactType)
			require.Equal(t, "alice@example.com", u.ContactValue)
			require.Equal(t, "hashed-secret", u.Password)
			require.Equal(t, entities.UserStatusPending, u.Status)
			require.Equal(t, now, u.CreatedAt)
			return nil
		})

		err = uc.SignUp(context.Background(), dtos.SignUpInput{
			Name:         "Alice",
			ContactType:  entities.ContactTypeEmail,
			ContactValue: "alice@example.com",
			Password:     "plain-secret",
		})
		require.NoError(t, err)
	})

	t.Run("returns ErrUserAlreadyExists when contact is taken", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		checker := mocks.NewMockUserExistenceChecker(ctrl)
		creator := mocks.NewMockUserCreator(ctrl)
		hasher := mocks.NewMockPasswordHasher(ctrl)

		uc, err := usecase.NewSignUpUseCase(checker, creator, hasher, fixedClock{now: now})
		require.NoError(t, err)

		hasher.EXPECT().Hash("plain-secret").Return("hashed-secret")
		checker.EXPECT().IsUserExists(gomock.Any(), "alice@example.com").Return(true, nil)

		err = uc.SignUp(context.Background(), dtos.SignUpInput{
			Name:         "Alice",
			ContactType:  entities.ContactTypeEmail,
			ContactValue: "alice@example.com",
			Password:     "plain-secret",
		})
		require.ErrorIs(t, err, entities.ErrUserAlreadyExists)
	})

	t.Run("propagates storage error from existence check", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		checker := mocks.NewMockUserExistenceChecker(ctrl)
		creator := mocks.NewMockUserCreator(ctrl)
		hasher := mocks.NewMockPasswordHasher(ctrl)

		uc, err := usecase.NewSignUpUseCase(checker, creator, hasher, fixedClock{now: now})
		require.NoError(t, err)

		dbErr := errors.New("connection refused")
		hasher.EXPECT().Hash("plain-secret").Return("hashed-secret")
		checker.EXPECT().IsUserExists(gomock.Any(), "alice@example.com").Return(false, dbErr)

		err = uc.SignUp(context.Background(), dtos.SignUpInput{
			Name:         "Alice",
			ContactType:  entities.ContactTypeEmail,
			ContactValue: "alice@example.com",
			Password:     "plain-secret",
		})
		require.ErrorIs(t, err, dbErr)
	})

	t.Run("rejects empty password before calling persistence", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		uc, err := usecase.NewSignUpUseCase(
			mocks.NewMockUserExistenceChecker(ctrl),
			mocks.NewMockUserCreator(ctrl),
			mocks.NewMockPasswordHasher(ctrl),
			fixedClock{now: now},
		)
		require.NoError(t, err)

		err = uc.SignUp(context.Background(), dtos.SignUpInput{
			Name:         "Alice",
			ContactType:  entities.ContactTypeEmail,
			ContactValue: "alice@example.com",
			Password:     "",
		})
		require.ErrorIs(t, err, entities.ErrEmptyPassword)
	})
}

func TestLoginUseCase(t *testing.T) {
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	ttl := 60 * time.Minute

	storedUser := entities.User{
		ID:           42,
		ContactType:  entities.ContactTypeEmail,
		ContactValue: "martin@test.com",
		Password:     "hashed-password",
	}

	t.Run("authenticates valid credentials and mints token with exact TTL", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		reader := mocks.NewMockUserReader(ctrl)
		hasher := mocks.NewMockPasswordHasher(ctrl)
		tokens := mocks.NewMockTokenGenerator(ctrl)

		uc, err := usecase.NewLoginUseCase(reader, hasher, tokens, fixedClock{now: now}, ttl)
		require.NoError(t, err)

		reader.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(storedUser, nil)
		hasher.EXPECT().Hash("secret").Return("hashed-password")
		tokens.EXPECT().GenerateAccessToken(users.TokenClaims{
			UserID:       42,
			ContactType:  entities.ContactTypeEmail,
			ContactValue: "martin@test.com",
			ExpiresAt:    now.Add(ttl),
		}).Return("signed-jwt", nil)

		out, err := uc.Login(context.Background(), dtos.UserLoginInput{
			ContactType:  entities.ContactTypeEmail,
			ContactValue: "martin@test.com",
			Password:     "secret",
		})
		require.NoError(t, err)
		require.Equal(t, "signed-jwt", out.AccessToken)
		require.Equal(t, int64(3600), out.ExpiredAt)
	})

	t.Run("returns ErrInvalidCredentials on wrong password", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		reader := mocks.NewMockUserReader(ctrl)
		hasher := mocks.NewMockPasswordHasher(ctrl)
		tokens := mocks.NewMockTokenGenerator(ctrl)

		uc, err := usecase.NewLoginUseCase(reader, hasher, tokens, fixedClock{now: now}, ttl)
		require.NoError(t, err)

		reader.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(storedUser, nil)
		hasher.EXPECT().Hash("wrong").Return("different-hash")

		_, err = uc.Login(context.Background(), dtos.UserLoginInput{
			ContactType:  entities.ContactTypeEmail,
			ContactValue: "martin@test.com",
			Password:     "wrong",
		})
		require.ErrorIs(t, err, entities.ErrInvalidCredentials)
	})

	t.Run("returns ErrUserNotFound when user does not exist", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		reader := mocks.NewMockUserReader(ctrl)
		hasher := mocks.NewMockPasswordHasher(ctrl)
		tokens := mocks.NewMockTokenGenerator(ctrl)

		uc, err := usecase.NewLoginUseCase(reader, hasher, tokens, fixedClock{now: now}, ttl)
		require.NoError(t, err)

		reader.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(entities.User{}, entities.ErrUserNotFound)

		_, err = uc.Login(context.Background(), dtos.UserLoginInput{
			ContactType:  entities.ContactTypeEmail,
			ContactValue: "missing@test.com",
			Password:     "secret",
		})
		require.ErrorIs(t, err, entities.ErrUserNotFound)
	})
}

func TestUserDetailUseCase(t *testing.T) {
	t.Run("returns mapped user output by ID", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		reader := mocks.NewMockUserReader(ctrl)
		uc, err := usecase.NewUserDetailUseCase(reader)
		require.NoError(t, err)

		expected := entities.User{
			ID:           1,
			Name:         "Martin",
			ContactType:  entities.ContactTypeEmail,
			ContactValue: "martin@test.com",
			Status:       entities.UserStatusActive,
		}
		reader.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(expected, nil)

		got, err := uc.UserDetail(context.Background(), dtos.UserDetailByIDQuery{ID: 1})
		require.NoError(t, err)
		require.Equal(t, dtos.ToUserOutput(expected), got)
	})

	t.Run("rejects nil query", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		uc, err := usecase.NewUserDetailUseCase(mocks.NewMockUserReader(ctrl))
		require.NoError(t, err)

		_, err = uc.UserDetail(context.Background(), nil)
		require.ErrorIs(t, err, entities.ErrEmptyLookupCriteria)
	})
}

func TestUserUpdateUseCase(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	t.Run("updates user atomically inside transaction with hashed password", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		reader := mocks.NewMockUserReader(ctrl)
		checker := mocks.NewMockUserExistenceChecker(ctrl)
		updater := mocks.NewMockUserUpdater(ctrl)
		txMgr := mocks.NewMockTransactionManager(ctrl)
		hasher := mocks.NewMockPasswordHasher(ctrl)

		uc, err := usecase.NewUserUpdateUseCase(reader, checker, updater, txMgr, hasher, fixedClock{now: now})
		require.NoError(t, err)

		reader.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(entities.User{ID: 5, Name: "Old"}, nil)
		checker.EXPECT().IsUserExists(gomock.Any(), "new@example.com").Return(false, nil)
		hasher.EXPECT().Hash("new-pass").Return("hashed-new-pass")

		txMgr.EXPECT().WithinTransaction(gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			},
		)
		updater.EXPECT().UpdateUser(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, changes *entities.UserChanges) error {
				require.Equal(t, int64(5), changes.ID)
				require.Equal(t, "New", *changes.Name)
				require.Equal(t, "new@example.com", *changes.ContactValue)
				require.Equal(t, "hashed-new-pass", *changes.Password)
				require.Equal(t, now, changes.UpdatedAt)
				return nil
			},
		)

		err = uc.UserUpdate(context.Background(), dtos.UserUpdateInput{
			ID:           5,
			Name:         strPtr("New"),
			ContactValue: strPtr("new@example.com"),
			Password:     strPtr("new-pass"),
		})
		require.NoError(t, err)
	})

	t.Run("returns ErrUserAlreadyExists when new contact value conflicts", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		reader := mocks.NewMockUserReader(ctrl)
		checker := mocks.NewMockUserExistenceChecker(ctrl)
		updater := mocks.NewMockUserUpdater(ctrl)
		txMgr := mocks.NewMockTransactionManager(ctrl)
		hasher := mocks.NewMockPasswordHasher(ctrl)

		uc, err := usecase.NewUserUpdateUseCase(reader, checker, updater, txMgr, hasher, fixedClock{now: now})
		require.NoError(t, err)

		reader.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(entities.User{ID: 5}, nil)
		checker.EXPECT().IsUserExists(gomock.Any(), "taken@example.com").Return(true, nil)

		err = uc.UserUpdate(context.Background(), dtos.UserUpdateInput{
			ID:           5,
			ContactValue: strPtr("taken@example.com"),
		})
		require.ErrorIs(t, err, entities.ErrUserAlreadyExists)
	})
}

func TestTransitionUserStatusUseCase(t *testing.T) {
	now := time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC)

	t.Run("transitions status via domain entity and persists changes", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		reader := mocks.NewMockUserReader(ctrl)
		updater := mocks.NewMockUserUpdater(ctrl)

		uc, err := usecase.NewTransitionUserStatusUseCase(reader, updater, fixedClock{now: now})
		require.NoError(t, err)

		reader.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(entities.User{
			ID:     3,
			Status: entities.UserStatusPending,
		}, nil)
		updater.EXPECT().UpdateUser(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, changes *entities.UserChanges) error {
				require.Equal(t, int64(3), changes.ID)
				require.NotNil(t, changes.Status)
				require.Equal(t, entities.UserStatusActive, *changes.Status)
				require.Equal(t, now, changes.UpdatedAt)
				return nil
			},
		)

		err = uc.TransitionUserStatus(context.Background(), dtos.TransitionUserStatusInput{
			ID:     3,
			Status: entities.UserStatusActive,
		})
		require.NoError(t, err)
	})

	t.Run("rejects invalid target status without calling updater", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		reader := mocks.NewMockUserReader(ctrl)
		updater := mocks.NewMockUserUpdater(ctrl)

		uc, err := usecase.NewTransitionUserStatusUseCase(reader, updater, fixedClock{now: now})
		require.NoError(t, err)

		reader.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(entities.User{
			ID:     3,
			Status: entities.UserStatusPending,
		}, nil)

		err = uc.TransitionUserStatus(context.Background(), dtos.TransitionUserStatusInput{
			ID:     3,
			Status: entities.UserStatus("INVALID"),
		})
		require.ErrorIs(t, err, entities.ErrInvalidUserStatus)
	})
}
