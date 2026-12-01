package v1

import (
	"net/url"
	"time"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/dtos"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/types"
	"github.com/invopop/validation"
)

// HTTP transport request/response DTOs own serialization tags (json/param),
// URL decoding, and HTTP payload validation so inner layers stay transport-agnostic.

type LoginRequest struct {
	ContactType  types.CONTACT_TYPE `json:"contact_type"`
	ContactValue string             `json:"contact_value"`
	Password     string             `json:"password"`
}

func (r LoginRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.ContactType, validation.Required, validation.In(types.CONTACT_TYPE_EMAIL, types.CONTACT_TYPE_PHONE)),
		validation.Field(&r.ContactValue, validation.Required),
		validation.Field(&r.Password, validation.Required),
	)
}

func (r LoginRequest) toInput() dtos.UserLoginInput {
	return dtos.UserLoginInput{
		ContactType:  entities.ContactType(r.ContactType),
		ContactValue: r.ContactValue,
		Password:     r.Password,
	}
}

type LoginResponse struct {
	AccessToken string `json:"access_token"`
	ExpiredAt   int64  `json:"expired_at"`
}

func toLoginResponse(out dtos.UserLoginOutput) LoginResponse {
	return LoginResponse{
		AccessToken: out.AccessToken,
		ExpiredAt:   out.ExpiredAt,
	}
}

type SignUpRequest struct {
	Name         string             `json:"name"`
	ContactType  types.CONTACT_TYPE `json:"contact_type"`
	ContactValue string             `json:"contact_value"`
	Password     string             `json:"password"`
}

func (r SignUpRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.Name, validation.Required),
		validation.Field(&r.Password, validation.Required),
		validation.Field(&r.ContactType, validation.Required, validation.In(types.CONTACT_TYPE_EMAIL, types.CONTACT_TYPE_PHONE)),
		validation.Field(&r.ContactValue, validation.Required),
	)
}

func (r SignUpRequest) toInput() dtos.SignUpInput {
	return dtos.SignUpInput{
		Name:         r.Name,
		ContactType:  entities.ContactType(r.ContactType),
		ContactValue: r.ContactValue,
		Password:     r.Password,
	}
}

type UserDetailByIDRequest struct {
	ID int64 `param:"id"`
}

func (r UserDetailByIDRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.ID, validation.Required, validation.Min(int64(1))),
	)
}

func (r UserDetailByIDRequest) toQuery() dtos.UserDetailQuery {
	return dtos.UserDetailByIDQuery{ID: r.ID}
}

type UserDetailByContactValueRequest struct {
	ContactValue string `param:"contact_value"`
}

func (r UserDetailByContactValueRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.ContactValue, validation.Required),
	)
}

func (r UserDetailByContactValueRequest) toQuery() (dtos.UserDetailQuery, error) {
	decoded, err := url.QueryUnescape(r.ContactValue)
	if err != nil {
		return nil, err
	}
	return dtos.UserDetailByContactQuery{ContactValue: decoded}, nil
}

type UserResponse struct {
	ID           int64              `json:"id"`
	Name         string             `json:"name"`
	ContactType  types.CONTACT_TYPE `json:"contact_type"`
	ContactValue string             `json:"contact_value"`
	BirthDate    *string            `json:"birth_date"`
	Language     *types.LANGUAGE    `json:"language"`
	Password     string             `json:"password"`
	Status       types.USER_STATUS  `json:"status"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    *time.Time         `json:"updated_at"`
}

func toUserResponse(u dtos.UserOutput) UserResponse {
	var lang *types.LANGUAGE
	if u.Language != nil {
		l := types.LANGUAGE(*u.Language)
		lang = &l
	}

	return UserResponse{
		ID:           u.ID,
		Name:         u.Name,
		ContactType:  types.CONTACT_TYPE(u.ContactType),
		ContactValue: u.ContactValue,
		BirthDate:    u.BirthDate,
		Language:     lang,
		Password:     u.Password,
		Status:       types.USER_STATUS(u.Status),
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}

type UserUpdateBody struct {
	Name         *string             `json:"name"`
	ContactType  *types.CONTACT_TYPE `json:"contact_type"`
	ContactValue *string             `json:"contact_value"`
	BirthDate    *string             `json:"birth_date"`
	Language     *types.LANGUAGE     `json:"language"`
	Password     *string             `json:"password"`
}

type UserUpdateRequest struct {
	ID int64 `param:"id"`
	UserUpdateBody
}

func (r UserUpdateRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.ID, validation.Required, validation.Min(int64(1))),
		validation.Field(&r.ContactType, validation.In(types.CONTACT_TYPE_EMAIL, types.CONTACT_TYPE_PHONE)),
		validation.Field(&r.Language, validation.In(types.LANGUAGE_EN, types.LANGUAGE_ID)),
	)
}

func (r UserUpdateRequest) toInput() dtos.UserUpdateInput {
	var contactType *entities.ContactType
	if r.ContactType != nil {
		ct := entities.ContactType(*r.ContactType)
		contactType = &ct
	}

	var language *entities.Language
	if r.Language != nil {
		l := entities.Language(*r.Language)
		language = &l
	}

	return dtos.UserUpdateInput{
		ID:           r.ID,
		Name:         r.Name,
		ContactType:  contactType,
		ContactValue: r.ContactValue,
		BirthDate:    r.BirthDate,
		Language:     language,
		Password:     r.Password,
	}
}

type TransitionUserStatusBody struct {
	Status types.USER_STATUS `json:"status"`
}

type TransitionUserStatusRequest struct {
	ID int64 `param:"id"`
	TransitionUserStatusBody
}

func (r TransitionUserStatusRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.ID, validation.Required, validation.Min(int64(1))),
		validation.Field(&r.Status, validation.Required, validation.In(types.ACTIVE, types.PENDING, types.REJECT, types.BANNED)),
	)
}

func (r TransitionUserStatusRequest) toInput() dtos.TransitionUserStatusInput {
	return dtos.TransitionUserStatusInput{
		ID:     r.ID,
		Status: entities.UserStatus(r.Status),
	}
}
