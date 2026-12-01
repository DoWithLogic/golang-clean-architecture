package v1_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	v1 "github.com/DoWithLogic/golang-clean-architecture/internal/app/users/delivery/http/v1"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/dtos"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
	mocks "github.com/DoWithLogic/golang-clean-architecture/mocks/users"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func setupRouter(h *v1.Handlers) *echo.Echo {
	e := echo.New()
	api := e.Group("/api/v1")
	passthroughAuth := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error { return next(c) }
	}
	h.MapRoutes(api, passthroughAuth)
	return e
}

func TestLoginHandler(t *testing.T) {
	t.Run("200 on valid login", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		authMock := mocks.NewMockAuthenticator(ctrl)
		authMock.EXPECT().Login(gomock.Any(), dtos.UserLoginInput{
			ContactType:  entities.ContactTypeEmail,
			ContactValue: "alice@example.com",
			Password:     "secret",
		}).Return(dtos.UserLoginOutput{AccessToken: "jwt-token", ExpiredAt: 3600}, nil)

		e := setupRouter(v1.NewHandlersWithDeps(v1.HandlerDeps{Authenticator: authMock}))

		body := `{"contact_type":"EMAIL","contact_value":"alice@example.com","password":"secret"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/user/public/login", bytes.NewBufferString(body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()

		e.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)

		var payload map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
		data := payload["data"].(map[string]any)
		require.Equal(t, "jwt-token", data["access_token"])
		require.Equal(t, float64(3600), data["expired_at"])
	})

	t.Run("401 when domain returns ErrInvalidCredentials", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		authMock := mocks.NewMockAuthenticator(ctrl)
		authMock.EXPECT().Login(gomock.Any(), gomock.Any()).Return(dtos.UserLoginOutput{}, entities.ErrInvalidCredentials)

		e := setupRouter(v1.NewHandlersWithDeps(v1.HandlerDeps{Authenticator: authMock}))

		body := `{"contact_type":"EMAIL","contact_value":"alice@example.com","password":"bad"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/user/public/login", bytes.NewBufferString(body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()

		e.ServeHTTP(rec, req)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("400 when payload fails validation", func(t *testing.T) {
		e := setupRouter(v1.NewHandlersWithDeps(v1.HandlerDeps{}))

		req := httptest.NewRequest(http.MethodPost, "/api/v1/user/public/login", bytes.NewBufferString(`{}`))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()

		e.ServeHTTP(rec, req)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestSignUpHandler(t *testing.T) {
	t.Run("409 when user already exists", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		regMock := mocks.NewMockRegistrar(ctrl)
		regMock.EXPECT().SignUp(gomock.Any(), dtos.SignUpInput{
			Name:         "Alice",
			ContactType:  entities.ContactTypeEmail,
			ContactValue: "alice@example.com",
			Password:     "secret",
		}).Return(entities.ErrUserAlreadyExists)

		e := setupRouter(v1.NewHandlersWithDeps(v1.HandlerDeps{Registrar: regMock}))

		body := `{"name":"Alice","contact_type":"EMAIL","contact_value":"alice@example.com","password":"secret"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/user/public/sign-up", bytes.NewBufferString(body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()

		e.ServeHTTP(rec, req)
		require.Equal(t, http.StatusConflict, rec.Code)
	})
}

func TestUserDetailHandlers(t *testing.T) {
	t.Run("404 when user is not found by ID", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		detailMock := mocks.NewMockUserDetailFinder(ctrl)
		detailMock.EXPECT().UserDetail(gomock.Any(), dtos.UserDetailByIDQuery{ID: 77}).
			Return(dtos.UserOutput{}, entities.ErrUserNotFound)

		e := setupRouter(v1.NewHandlersWithDeps(v1.HandlerDeps{UserDetailFinder: detailMock}))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/user/77/detail", nil)
		rec := httptest.NewRecorder()

		e.ServeHTTP(rec, req)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("decodes url-escaped contact value in HTTP delivery layer", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		detailMock := mocks.NewMockUserDetailFinder(ctrl)
		detailMock.EXPECT().UserDetail(gomock.Any(), dtos.UserDetailByContactQuery{ContactValue: "john+1@example.com"}).
			Return(dtos.UserOutput{ID: 3, Name: "John", ContactType: entities.ContactTypeEmail, ContactValue: "john+1@example.com"}, nil)

		e := setupRouter(v1.NewHandlersWithDeps(v1.HandlerDeps{UserDetailFinder: detailMock}))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/user/contact/john%2B1%40example.com/detail", nil)
		rec := httptest.NewRecorder()

		e.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestTransitionUserStatusHandler(t *testing.T) {
	t.Run("400 when status is invalid", func(t *testing.T) {
		e := setupRouter(v1.NewHandlersWithDeps(v1.HandlerDeps{}))

		req := httptest.NewRequest(http.MethodPut, "/api/v1/user/1/status/transition", bytes.NewBufferString(`{"status":"BOGUS"}`))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()

		e.ServeHTTP(rec, req)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("500 when unexpected infrastructure error occurs", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		transitionMock := mocks.NewMockUserStatusTransitioner(ctrl)
		transitionMock.EXPECT().TransitionUserStatus(gomock.Any(), dtos.TransitionUserStatusInput{
			ID:     1,
			Status: entities.UserStatusActive,
		}).Return(errors.New("db timeout"))

		e := setupRouter(v1.NewHandlersWithDeps(v1.HandlerDeps{UserStatusTransitioner: transitionMock}))

		req := httptest.NewRequest(http.MethodPut, "/api/v1/user/1/status/transition", bytes.NewBufferString(`{"status":"ACTIVE"}`))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()

		e.ServeHTTP(rec, req)
		require.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}
