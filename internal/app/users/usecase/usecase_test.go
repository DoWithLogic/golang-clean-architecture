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

type useCaseMocks struct {
	repo   *mocks.MockRepository
	hasher *mocks.MockPasswordHasher
	tokens *mocks.MockTokenGenerator
}

func newUseCaseMocks(t *testing.T) useCaseMocks {
	t.Helper()
	ctrl := gomock.NewController(t)
	return useCaseMocks{
		repo:   mocks.NewMockRepository(ctrl),
		hasher: mocks.NewMockPasswordHasher(ctrl),
		tokens: mocks.NewMockTokenGenerator(ctrl),
	}
}

func TestNewUseCase_ValidatesRequiredDependencies(t *testing.T) {
	_, err := usecase.NewUseCase(usecase.Dependencies{})
	require.Error(t, err)
}

func TestSignUpUseCase(t *testing.T) {
	now := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	dbErr := errors.New("connection refused")
	validInput := dtos.SignUpInput{
		Name:         "Alice",
		ContactType:  entities.ContactTypeEmail,
		ContactValue: "alice@example.com",
		Password:     "plain-secret",
	}

	tests := []struct {
		name    string
		input   dtos.SignUpInput
		setup   func(m useCaseMocks)
		wantErr error
	}{
		{
			name:  "creates user with hashed password and pending status",
			input: validInput,
			setup: func(m useCaseMocks) {
				m.hasher.EXPECT().Hash("plain-secret").Return("hashed-secret")
				m.repo.EXPECT().IsUserExists(gomock.Any(), "alice@example.com").Return(false, nil)
				m.repo.EXPECT().AddUser(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, u *entities.User) error {
					require.Equal(t, "Alice", u.Name)
					require.Equal(t, entities.ContactTypeEmail, u.ContactType)
					require.Equal(t, "alice@example.com", u.ContactValue)
					require.Equal(t, "hashed-secret", u.Password)
					require.Equal(t, entities.UserStatusPending, u.Status)
					require.Equal(t, now, u.CreatedAt)
					return nil
				})
			},
		},
		{
			name:  "returns ErrUserAlreadyExists when contact is taken",
			input: validInput,
			setup: func(m useCaseMocks) {
				m.hasher.EXPECT().Hash("plain-secret").Return("hashed-secret")
				m.repo.EXPECT().IsUserExists(gomock.Any(), "alice@example.com").Return(true, nil)
			},
			wantErr: entities.ErrUserAlreadyExists,
		},
		{
			name:  "propagates storage error from existence check",
			input: validInput,
			setup: func(m useCaseMocks) {
				m.hasher.EXPECT().Hash("plain-secret").Return("hashed-secret")
				m.repo.EXPECT().IsUserExists(gomock.Any(), "alice@example.com").Return(false, dbErr)
			},
			wantErr: dbErr,
		},
		{
			name: "rejects empty password before calling persistence",
			input: dtos.SignUpInput{
				Name:         "Alice",
				ContactType:  entities.ContactTypeEmail,
				ContactValue: "alice@example.com",
			},
			setup:   func(useCaseMocks) {},
			wantErr: entities.ErrEmptyPassword,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newUseCaseMocks(t)
			tt.setup(m)

			uc, err := usecase.NewSignUpUseCase(m.repo, m.repo, m.hasher, fixedClock{now: now})
			require.NoError(t, err)

			err = uc.SignUp(context.Background(), tt.input)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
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

	tests := []struct {
		name    string
		input   dtos.UserLoginInput
		setup   func(m useCaseMocks)
		want    dtos.UserLoginOutput
		wantErr error
	}{
		{
			name: "authenticates valid credentials and mints token with exact TTL",
			input: dtos.UserLoginInput{
				ContactType:  entities.ContactTypeEmail,
				ContactValue: "martin@test.com",
				Password:     "secret",
			},
			setup: func(m useCaseMocks) {
				m.repo.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(storedUser, nil)
				m.hasher.EXPECT().Hash("secret").Return("hashed-password")
				m.tokens.EXPECT().GenerateAccessToken(users.TokenClaims{
					UserID:       42,
					ContactType:  entities.ContactTypeEmail,
					ContactValue: "martin@test.com",
					ExpiresAt:    now.Add(ttl),
				}).Return("signed-jwt", nil)
			},
			want: dtos.UserLoginOutput{AccessToken: "signed-jwt", ExpiredAt: 3600},
		},
		{
			name: "returns ErrInvalidCredentials on wrong password",
			input: dtos.UserLoginInput{
				ContactType:  entities.ContactTypeEmail,
				ContactValue: "martin@test.com",
				Password:     "wrong",
			},
			setup: func(m useCaseMocks) {
				m.repo.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(storedUser, nil)
				m.hasher.EXPECT().Hash("wrong").Return("different-hash")
			},
			wantErr: entities.ErrInvalidCredentials,
		},
		{
			name: "returns ErrUserNotFound when user does not exist",
			input: dtos.UserLoginInput{
				ContactType:  entities.ContactTypeEmail,
				ContactValue: "missing@test.com",
				Password:     "secret",
			},
			setup: func(m useCaseMocks) {
				m.repo.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(entities.User{}, entities.ErrUserNotFound)
			},
			wantErr: entities.ErrUserNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newUseCaseMocks(t)
			tt.setup(m)

			uc, err := usecase.NewLoginUseCase(m.repo, m.hasher, m.tokens, fixedClock{now: now}, ttl)
			require.NoError(t, err)

			out, err := uc.Login(context.Background(), tt.input)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, out)
		})
	}
}

func TestUserDetailUseCase(t *testing.T) {
	t.Run("returns mapped user output by ID", func(t *testing.T) {
		m := newUseCaseMocks(t)
		uc, err := usecase.NewUserDetailUseCase(m.repo)
		require.NoError(t, err)

		expected := entities.User{
			ID:           1,
			Name:         "Martin",
			ContactType:  entities.ContactTypeEmail,
			ContactValue: "martin@test.com",
			Status:       entities.UserStatusActive,
		}
		m.repo.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(expected, nil)

		got, err := uc.UserDetail(context.Background(), dtos.UserDetailByIDQuery{ID: 1})
		require.NoError(t, err)
		require.Equal(t, dtos.ToUserOutput(expected), got)
	})

	t.Run("rejects nil query", func(t *testing.T) {
		m := newUseCaseMocks(t)
		uc, err := usecase.NewUserDetailUseCase(m.repo)
		require.NoError(t, err)

		_, err = uc.UserDetail(context.Background(), nil)
		require.ErrorIs(t, err, entities.ErrEmptyLookupCriteria)
	})
}

func TestUserUpdateUseCase(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	t.Run("updates user atomically inside transaction with hashed password", func(t *testing.T) {
		m := newUseCaseMocks(t)
		uc, err := usecase.NewUserUpdateUseCase(m.repo, m.repo, m.repo, m.repo, m.hasher, fixedClock{now: now})
		require.NoError(t, err)

		m.repo.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(entities.User{ID: 5, Name: "Old"}, nil)
		m.repo.EXPECT().IsUserExists(gomock.Any(), "new@example.com").Return(false, nil)
		m.hasher.EXPECT().Hash("new-pass").Return("hashed-new-pass")

		m.repo.EXPECT().WithinTransaction(gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			},
		)
		m.repo.EXPECT().UpdateUser(gomock.Any(), gomock.Any()).DoAndReturn(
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
		m := newUseCaseMocks(t)
		uc, err := usecase.NewUserUpdateUseCase(m.repo, m.repo, m.repo, m.repo, m.hasher, fixedClock{now: now})
		require.NoError(t, err)

		m.repo.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(entities.User{ID: 5}, nil)
		m.repo.EXPECT().IsUserExists(gomock.Any(), "taken@example.com").Return(true, nil)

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
		m := newUseCaseMocks(t)
		uc, err := usecase.NewTransitionUserStatusUseCase(m.repo, m.repo, fixedClock{now: now})
		require.NoError(t, err)

		m.repo.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(entities.User{
			ID:     3,
			Status: entities.UserStatusPending,
		}, nil)
		m.repo.EXPECT().UpdateUser(gomock.Any(), gomock.Any()).DoAndReturn(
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
		m := newUseCaseMocks(t)
		uc, err := usecase.NewTransitionUserStatusUseCase(m.repo, m.repo, fixedClock{now: now})
		require.NoError(t, err)

		m.repo.EXPECT().UserDetail(gomock.Any(), gomock.Any()).Return(entities.User{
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
