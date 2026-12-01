package repository

import (
	"time"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
	"gorm.io/gorm"
)

// userModel is the GORM persistence representation of the users table.
// Keeping ORM tags and soft-delete fields here isolates domain entities from database details.
type userModel struct {
	ID           int64          `gorm:"column:id;primaryKey;autoIncrement"`
	Name         string         `gorm:"column:name"`
	ContactType  string         `gorm:"column:contact_type"`
	ContactValue string         `gorm:"column:contact_value"`
	BirthDate    *string        `gorm:"column:birth_date"`
	Language     *string        `gorm:"column:language"`
	Password     string         `gorm:"column:password"`
	Status       string         `gorm:"column:status"`
	CreatedAt    time.Time      `gorm:"column:created_at"`
	UpdatedAt    *time.Time     `gorm:"column:updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (userModel) TableName() string { return "users" }

func toUserModel(u *entities.User) *userModel {
	var lang *string
	if u.Language != nil {
		s := string(*u.Language)
		lang = &s
	}

	return &userModel{
		ID:           u.ID,
		Name:         u.Name,
		ContactType:  string(u.ContactType),
		ContactValue: u.ContactValue,
		BirthDate:    u.BirthDate,
		Language:     lang,
		Password:     u.Password,
		Status:       string(u.Status),
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}

func (m userModel) toEntity() entities.User {
	var lang *entities.Language
	if m.Language != nil {
		l := entities.Language(*m.Language)
		lang = &l
	}

	return entities.User{
		ID:           m.ID,
		Name:         m.Name,
		ContactType:  entities.ContactType(m.ContactType),
		ContactValue: m.ContactValue,
		BirthDate:    m.BirthDate,
		Language:     lang,
		Password:     m.Password,
		Status:       entities.UserStatus(m.Status),
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}

func toUpdateColumns(c *entities.UserChanges) map[string]any {
	cols := map[string]any{
		"updated_at": c.UpdatedAt,
	}

	if c.Name != nil {
		cols["name"] = *c.Name
	}
	if c.ContactType != nil {
		cols["contact_type"] = string(*c.ContactType)
	}
	if c.ContactValue != nil {
		cols["contact_value"] = *c.ContactValue
	}
	if c.BirthDate != nil {
		cols["birth_date"] = *c.BirthDate
	}
	if c.Language != nil {
		cols["language"] = string(*c.Language)
	}
	if c.Password != nil {
		cols["password"] = *c.Password
	}
	if c.Status != nil {
		cols["status"] = string(*c.Status)
	}

	return cols
}
