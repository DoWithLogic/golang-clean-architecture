package entities_test

import (
	"testing"
	"time"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
	"github.com/stretchr/testify/require"
)

func strPtr(s string) *string                         { return &s }
func contactTypePtr(c entities.ContactType) *entities.ContactType { return &c }
func langPtr(l entities.Language) *entities.Language  { return &l }

func TestNewUser(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name         string
		userName     string
		contactType  entities.ContactType
		contactValue string
		passwordHash string
		wantErr      error
	}{
		{
			name:         "valid email user defaults to pending status",
			userName:     "  Alice  ",
			contactType:  entities.ContactTypeEmail,
			contactValue: " alice@example.com ",
			passwordHash: "hashed-secret",
		},
		{
			name:         "valid phone user",
			userName:     "Bob",
			contactType:  entities.ContactTypePhone,
			contactValue: "+628123456789",
			passwordHash: "hashed-secret",
		},
		{
			name:         "empty name rejected",
			userName:     "   ",
			contactType:  entities.ContactTypeEmail,
			contactValue: "alice@example.com",
			passwordHash: "hashed-secret",
			wantErr:      entities.ErrEmptyName,
		},
		{
			name:         "invalid contact type rejected",
			userName:     "Alice",
			contactType:  entities.ContactType("FAX"),
			contactValue: "12345",
			passwordHash: "hashed-secret",
			wantErr:      entities.ErrInvalidContactType,
		},
		{
			name:         "empty contact value rejected",
			userName:     "Alice",
			contactType:  entities.ContactTypeEmail,
			contactValue: "  ",
			passwordHash: "hashed-secret",
			wantErr:      entities.ErrEmptyContactValue,
		},
		{
			name:         "empty password hash rejected",
			userName:     "Alice",
			contactType:  entities.ContactTypeEmail,
			contactValue: "alice@example.com",
			passwordHash: "",
			wantErr:      entities.ErrEmptyPassword,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := entities.NewUser(tt.userName, tt.contactType, tt.contactValue, tt.passwordHash, now)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}

			require.NoError(t, err)
			require.Equal(t, entities.UserStatusPending, user.Status)
			require.Equal(t, now, user.CreatedAt)
			require.Equal(t, tt.passwordHash, user.Password)
		})
	}
}

func TestUser_IsPasswordValid(t *testing.T) {
	u := entities.User{Password: "sha256-digest"}

	require.True(t, u.IsPasswordValid("sha256-digest"))
	require.False(t, u.IsPasswordValid("wrong-digest"))
	require.False(t, u.IsPasswordValid(""))
	require.False(t, (entities.User{}).IsPasswordValid(""))
}

func TestUser_TransitionStatus(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	t.Run("valid transition updates user and produces UserChanges", func(t *testing.T) {
		u := entities.User{ID: 7, Status: entities.UserStatusPending}

		changes, err := u.TransitionStatus(entities.UserStatusActive, now)
		require.NoError(t, err)
		require.Equal(t, entities.UserStatusActive, u.Status)
		require.NotNil(t, u.UpdatedAt)
		require.Equal(t, now, *u.UpdatedAt)
		require.Equal(t, int64(7), changes.ID)
		require.NotNil(t, changes.Status)
		require.Equal(t, entities.UserStatusActive, *changes.Status)
		require.Equal(t, now, changes.UpdatedAt)
	})

	t.Run("invalid target status rejected", func(t *testing.T) {
		u := entities.User{ID: 7, Status: entities.UserStatusPending}
		_, err := u.TransitionStatus(entities.UserStatus("UNKNOWN"), now)
		require.ErrorIs(t, err, entities.ErrInvalidUserStatus)
	})

	t.Run("invalid user id rejected", func(t *testing.T) {
		u := entities.User{ID: 0, Status: entities.UserStatusPending}
		_, err := u.TransitionStatus(entities.UserStatusActive, now)
		require.ErrorIs(t, err, entities.ErrInvalidUserID)
	})
}

func TestUser_ApplyChanges(t *testing.T) {
	now := time.Date(2026, 12, 1, 13, 0, 0, 0, time.UTC)

	t.Run("applies valid partial profile update", func(t *testing.T) {
		u := entities.User{
			ID:           10,
			Name:         "Old Name",
			ContactType:  entities.ContactTypeEmail,
			ContactValue: "old@example.com",
		}

		changes, err := u.ApplyChanges(entities.UserChanges{
			Name:         strPtr("New Name"),
			ContactType:  contactTypePtr(entities.ContactTypePhone),
			ContactValue: strPtr("+62811111111"),
			Language:     langPtr(entities.LanguageEN),
			BirthDate:    strPtr("1995-05-05"),
		}, now)
		require.NoError(t, err)
		require.Equal(t, "New Name", u.Name)
		require.Equal(t, entities.ContactTypePhone, u.ContactType)
		require.Equal(t, "+62811111111", u.ContactValue)
		require.NotNil(t, u.Language)
		require.Equal(t, entities.LanguageEN, *u.Language)
		require.Equal(t, int64(10), changes.ID)
		require.Equal(t, now, changes.UpdatedAt)
	})

	t.Run("rejects invalid language", func(t *testing.T) {
		u := entities.User{ID: 10}
		_, err := u.ApplyChanges(entities.UserChanges{
			Language: langPtr(entities.Language("FR")),
		}, now)
		require.ErrorIs(t, err, entities.ErrInvalidLanguage)
	})

	t.Run("rejects blank name", func(t *testing.T) {
		u := entities.User{ID: 10}
		_, err := u.ApplyChanges(entities.UserChanges{
			Name: strPtr("   "),
		}, now)
		require.ErrorIs(t, err, entities.ErrEmptyName)
	})
}

func TestNewUserFilter(t *testing.T) {
	empty := entities.NewUserFilter()
	require.True(t, empty.IsEmpty())

	byID := entities.NewUserFilter(entities.WithID(42))
	require.False(t, byID.IsEmpty())
	require.NotNil(t, byID.ID)
	require.Equal(t, int64(42), *byID.ID)

	byContact := entities.NewUserFilter(entities.WithContactValue("a@b.com"))
	require.False(t, byContact.IsEmpty())
	require.NotNil(t, byContact.ContactValue)
	require.Equal(t, "a@b.com", *byContact.ContactValue)
}
