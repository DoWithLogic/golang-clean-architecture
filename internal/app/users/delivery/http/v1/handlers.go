package v1

import (
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/observability/instrumentation"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/response"
	"github.com/labstack/echo/v4"
)

// HandlerDeps injects segregated use-case ports into HTTP handlers (ISP + DIP).
type HandlerDeps struct {
	Authenticator          users.Authenticator
	Registrar              users.Registrar
	UserDetailFinder       users.UserDetailFinder
	UserProfileUpdater     users.UserProfileUpdater
	UserStatusTransitioner users.UserStatusTransitioner
}

type Handlers struct {
	auth       users.Authenticator
	registrar  users.Registrar
	detail     users.UserDetailFinder
	updater    users.UserProfileUpdater
	transition users.UserStatusTransitioner
}

// NewHandlersWithDeps wires handlers from individual segregated use-case ports.
func NewHandlersWithDeps(deps HandlerDeps) *Handlers {
	return &Handlers{
		auth:       deps.Authenticator,
		registrar:  deps.Registrar,
		detail:     deps.UserDetailFinder,
		updater:    deps.UserProfileUpdater,
		transition: deps.UserStatusTransitioner,
	}
}

// NewHandlers is a convenience constructor when a composed users.Usecase is provided.
func NewHandlers(uc users.Usecase) *Handlers {
	return NewHandlersWithDeps(HandlerDeps{
		Authenticator:          uc,
		Registrar:              uc,
		UserDetailFinder:       uc,
		UserProfileUpdater:     uc,
		UserStatusTransitioner: uc,
	})
}

// @Summary		Login
// @Description	Login
// @ID			login
// @Tags		Users
// @Accept		json
// @Produce		json
// @Param		body	body		LoginRequest							true	"Login Request"
// @Success		200  	{object}	response.Success{data=LoginResponse}			"SUCCESS"
// @Failure		500		{object}	response.FailedResponse							"INTERNAL_SERVER__ERROR"
// @Router		/user/public/login [post]
func (h *Handlers) LoginHandler(c echo.Context) error {
	ctx, span := instrumentation.NewTraceSpan(c.Request().Context(), "LoginHandler")
	defer span.End()

	var request LoginRequest
	if err := c.Bind(&request); err != nil {
		return response.ErrorBuilder(response.BadRequest(err)).Send(c)
	}

	if err := request.Validate(); err != nil {
		return response.ErrorBuilder(response.BadRequest(err)).Send(c)
	}

	authData, err := h.auth.Login(ctx, request.toInput())
	if err != nil {
		return response.ErrorBuilder(mapDomainError(err)).Send(c)
	}

	return response.SuccessBuilder(toLoginResponse(authData)).Send(c)
}

// @Summary		Sign Up
// @Description	Sign Up
// @ID			sign-up
// @Tags		Users
// @Accept		json
// @Produce		json
// @Param		body	body		SignUpRequest		true	"Sign Up Request"
// @Success		200		{object}	response.ResponseFormat			"SUCCESS"
// @Failure		500		{object}	response.FailedResponse			"INTERNAL_SERVER__ERROR"
// @Router		/user/public/sign-up [post]
func (h *Handlers) SignUpHandler(c echo.Context) error {
	ctx, span := instrumentation.NewTraceSpan(c.Request().Context(), "SignUpHandler")
	defer span.End()

	var request SignUpRequest
	if err := c.Bind(&request); err != nil {
		return response.ErrorBuilder(response.BadRequest(err)).Send(c)
	}

	if err := request.Validate(); err != nil {
		return response.ErrorBuilder(response.BadRequest(err)).Send(c)
	}

	if err := h.registrar.SignUp(ctx, request.toInput()); err != nil {
		return response.ErrorBuilder(mapDomainError(err)).Send(c)
	}

	return response.SuccessBuilder(nil).Send(c)
}

// @Summary		User Detail By ID
// @Description	User Detail By ID
// @ID			user-detail-by-id
// @Tags		Users
// @Accept		json
// @Produce		json
// @Param		id		path		int									true	"User ID"
// @Success		200  	{object}	response.Success{data=UserResponse}			"SUCCESS"
// @Failure		500		{object}	response.FailedResponse						"INTERNAL_SERVER__ERROR"
// @Router		/user/{id}/detail [get]
// @Security	BearerToken
func (h *Handlers) UserDetailByIDHandler(c echo.Context) error {
	ctx, span := instrumentation.NewTraceSpan(c.Request().Context(), "UserDetailByIDHandler")
	defer span.End()

	var request UserDetailByIDRequest
	if err := c.Bind(&request); err != nil {
		return response.ErrorBuilder(response.BadRequest(err)).Send(c)
	}

	if err := request.Validate(); err != nil {
		return response.ErrorBuilder(response.BadRequest(err)).Send(c)
	}

	userData, err := h.detail.UserDetail(ctx, request.toQuery())
	if err != nil {
		return response.ErrorBuilder(mapDomainError(err)).Send(c)
	}

	return response.SuccessBuilder(toUserResponse(userData)).Send(c)
}

// @Summary		User Detail By Contact
// @Description	User Detail By Contact
// @ID			user-detail-by-contact
// @Tags		Users
// @Accept		json
// @Produce		json
// @Param		contact_value		path		string								true	"User Contact"
// @Success		200  				{object}	response.Success{data=UserResponse}			"SUCCESS"
// @Failure		500					{object}	response.FailedResponse						"INTERNAL_SERVER__ERROR"
// @Router		/user/contact/{contact_value}/detail [get]
// @Security	BearerToken
func (h *Handlers) UserDetailByContactValueHandler(c echo.Context) error {
	ctx, span := instrumentation.NewTraceSpan(c.Request().Context(), "UserDetailByContactValueHandler")
	defer span.End()

	var request UserDetailByContactValueRequest
	if err := c.Bind(&request); err != nil {
		return response.ErrorBuilder(response.BadRequest(err)).Send(c)
	}

	if err := request.Validate(); err != nil {
		return response.ErrorBuilder(response.BadRequest(err)).Send(c)
	}

	query, err := request.toQuery()
	if err != nil {
		return response.ErrorBuilder(response.BadRequest(err)).Send(c)
	}

	userData, err := h.detail.UserDetail(ctx, query)
	if err != nil {
		return response.ErrorBuilder(mapDomainError(err)).Send(c)
	}

	return response.SuccessBuilder(toUserResponse(userData)).Send(c)
}

// @Summary		Update User
// @Description	Update User
// @ID			update-user
// @Tags		Users
// @Accept		json
// @Produce		json
// @Param		id		path		int										true	"User ID"
// @Param		body	body		UserUpdateRequest						true	"Update User Request"
// @Success		200		{object}	response.ResponseFormat							"SUCCESS"
// @Failure		500		{object}	response.FailedResponse							"INTERNAL_SERVER__ERROR"
// @Router		/user/{id}/update [patch]
// @Security	BearerToken
func (h *Handlers) UpdateUserHandler(c echo.Context) error {
	ctx, span := instrumentation.NewTraceSpan(c.Request().Context(), "UpdateUserHandler")
	defer span.End()

	var request UserUpdateRequest
	if err := c.Bind(&request); err != nil {
		return response.ErrorBuilder(response.BadRequest(err)).Send(c)
	}

	if err := request.Validate(); err != nil {
		return response.ErrorBuilder(response.BadRequest(err)).Send(c)
	}

	if err := h.updater.UserUpdate(ctx, request.toInput()); err != nil {
		return response.ErrorBuilder(mapDomainError(err)).Send(c)
	}

	return response.SuccessBuilder(nil).Send(c)
}

// @Summary		Transition User Status
// @Description	Transition User Status
// @ID			transition-user-status
// @Tags		Users
// @Accept		json
// @Produce		json
// @Param		id		path		int										true	"User ID"
// @Param		body	body		TransitionUserStatusRequest				true	"Transition User Status Request"
// @Success		200		{object}	response.ResponseFormat							"SUCCESS"
// @Failure		500		{object}	response.FailedResponse							"INTERNAL_SERVER__ERROR"
// @Router		/user/{id}/status/transition [put]
// @Security	BearerToken
func (h *Handlers) TransitionUserStatusHandler(c echo.Context) error {
	ctx, span := instrumentation.NewTraceSpan(c.Request().Context(), "TransitionUserStatusHandler")
	defer span.End()

	var request TransitionUserStatusRequest
	if err := c.Bind(&request); err != nil {
		return response.ErrorBuilder(response.BadRequest(err)).Send(c)
	}

	if err := request.Validate(); err != nil {
		return response.ErrorBuilder(response.BadRequest(err)).Send(c)
	}

	if err := h.transition.TransitionUserStatus(ctx, request.toInput()); err != nil {
		return response.ErrorBuilder(mapDomainError(err)).Send(c)
	}

	return response.SuccessBuilder(nil).Send(c)
}
