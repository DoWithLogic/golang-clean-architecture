package dtos

import "github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"

// UserDetailQuery defines a polymorphic lookup specification for fetching a user (OCP).
type UserDetailQuery interface {
	ToFilterOption() entities.UserDetailOption
}

// UserDetailByIDQuery looks up a user by ID.
type UserDetailByIDQuery struct {
	ID int64
}

func (q UserDetailByIDQuery) ToFilterOption() entities.UserDetailOption {
	return entities.WithID(q.ID)
}

// UserDetailByContactQuery looks up a user by contact value.
type UserDetailByContactQuery struct {
	ContactValue string
}

func (q UserDetailByContactQuery) ToFilterOption() entities.UserDetailOption {
	return entities.WithContactValue(q.ContactValue)
}

// ToUserOutput maps a domain User entity to a plain boundary output model.
func ToUserOutput(u entities.User) UserOutput {
	return UserOutput{
		ID:           u.ID,
		Name:         u.Name,
		ContactType:  u.ContactType,
		ContactValue: u.ContactValue,
		BirthDate:    u.BirthDate,
		Language:     u.Language,
		Password:     u.Password,
		Status:       u.Status,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}
