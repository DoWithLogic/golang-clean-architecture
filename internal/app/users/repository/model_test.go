package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
	"github.com/stretchr/testify/require"
)

func TestUserModelRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	updated := now.Add(time.Hour)
	birthDate := "1990-01-01"
	lang := entities.LanguageEN

	entity := entities.User{
		ID:           12,
		Name:         "Jane Doe",
		ContactType:  entities.ContactTypeEmail,
		ContactValue: "jane@example.com",
		BirthDate:    &birthDate,
		Language:     &lang,
		Password:     "hashed",
		Status:       entities.UserStatusActive,
		CreatedAt:    now,
		UpdatedAt:    &updated,
	}

	model := toUserModel(&entity)
	require.Equal(t, "users", model.TableName())
	require.Equal(t, entity, model.toEntity())
}

func TestToUpdateColumns_OnlyIncludesProvidedFields(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	name := "Updated"
	status := entities.UserStatusActive

	cols := toUpdateColumns(&entities.UserChanges{
		ID:        1,
		Name:      &name,
		Status:    &status,
		UpdatedAt: now,
	})

	require.Equal(t, map[string]any{
		"name":       "Updated",
		"status":     "ACTIVE",
		"updated_at": now,
	}, cols)
}

func TestRepository_UserDetail_RejectsEmptyFilter(t *testing.T) {
	repo := NewRepository(nil)

	_, err := repo.UserDetail(context.Background())
	require.ErrorIs(t, err, entities.ErrEmptyLookupCriteria)
}
