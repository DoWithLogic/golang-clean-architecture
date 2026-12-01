package repository

import (
	"context"
	"errors"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/observability/instrumentation"
	"gorm.io/gorm"
)

var _ users.Repository = (*Repository)(nil)

type txContextKey struct{}

// Repository is the GORM-backed persistence adapter implementing all user persistence ports.
type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) dbFromContext(ctx context.Context) *gorm.DB {
	if tx, ok := ctx.Value(txContextKey{}).(*gorm.DB); ok && tx != nil {
		return tx.WithContext(ctx)
	}
	return r.db.WithContext(ctx)
}

func (r *Repository) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txContextKey{}, tx))
	})
}

func (r *Repository) AddUser(ctx context.Context, user *entities.User) error {
	ctx, span := instrumentation.NewTraceSpan(ctx, "AddUserRepo")
	defer span.End()

	model := toUserModel(user)
	if err := r.dbFromContext(ctx).Create(model).Error; err != nil {
		return err
	}

	user.ID = model.ID
	return nil
}

func (r *Repository) IsUserExists(ctx context.Context, contactValue string) (bool, error) {
	ctx, span := instrumentation.NewTraceSpan(ctx, "IsUserExistsRepo")
	defer span.End()

	var count int64
	err := r.dbFromContext(ctx).
		Model(&userModel{}).
		Where("contact_value = ?", contactValue).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *Repository) UserDetail(ctx context.Context, opts ...entities.UserDetailOption) (entities.User, error) {
	ctx, span := instrumentation.NewTraceSpan(ctx, "UserDetailRepo")
	defer span.End()

	filter := entities.NewUserFilter(opts...)
	if filter.IsEmpty() {
		return entities.User{}, entities.ErrEmptyLookupCriteria
	}

	query := r.dbFromContext(ctx).Model(&userModel{})
	if filter.ID != nil {
		query = query.Where("id = ?", *filter.ID)
	}
	if filter.ContactValue != nil {
		query = query.Where("contact_value = ?", *filter.ContactValue)
	}

	var model userModel
	if err := query.Take(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entities.User{}, entities.ErrUserNotFound
		}
		return entities.User{}, err
	}

	return model.toEntity(), nil
}

func (r *Repository) UpdateUser(ctx context.Context, changes *entities.UserChanges) error {
	ctx, span := instrumentation.NewTraceSpan(ctx, "UpdateUserRepo")
	defer span.End()

	return r.dbFromContext(ctx).
		Model(&userModel{}).
		Where("id = ?", changes.ID).
		Updates(toUpdateColumns(changes)).Error
}
