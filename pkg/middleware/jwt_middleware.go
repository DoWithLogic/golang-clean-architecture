package middleware

import (
	"context"
	"errors"
	"strings"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/jwt"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/response"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/types"
	"github.com/labstack/echo/v4"
)

var (
	ErrInvalidAuthenticationCredentials = errors.New("invalid authentication credentials")
)

// TokenVerifier abstracts JWT verification so HTTP middleware does not depend
// on a concrete JWT/Redis factory implementation (DIP + ISP).
type TokenVerifier interface {
	VerifyJWT(ctx context.Context, tokenString string) (*jwt.JWTClaims, error)
}

type Middleware struct {
	tokenVerifier TokenVerifier
}

func New(tokenVerifier TokenVerifier) *Middleware {
	return &Middleware{tokenVerifier: tokenVerifier}
}

func (m *Middleware) JWTMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			tokenString := c.Request().Header.Get(types.AuthorizationHeaderKey.String())
			if tokenString == "" {
				return response.ErrorBuilder(response.Unauthorized(ErrInvalidAuthenticationCredentials)).Send(c)
			}

			tokenString = strings.TrimPrefix(tokenString, "Bearer ")

			claims, err := m.tokenVerifier.VerifyJWT(c.Request().Context(), tokenString)
			if err != nil {
				return response.ErrorBuilder(response.Unauthorized(ErrInvalidAuthenticationCredentials)).Send(c)
			}

			embedClaimedDataIntoContext(c, embedClaimedDataIntoContextOpts{claimedData: claims})

			return next(c)
		}
	}
}
