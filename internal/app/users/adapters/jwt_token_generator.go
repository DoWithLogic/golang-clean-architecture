package adapters

import (
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users"
	jwtPkg "github.com/DoWithLogic/golang-clean-architecture/pkg/jwt"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/types"
	"github.com/golang-jwt/jwt/v5"
)

var _ users.TokenGenerator = (*JWTTokenGenerator)(nil)

// JWTTokenGenerator adapts pkg/jwt.JWTFactory to the domain TokenGenerator port.
type JWTTokenGenerator struct {
	factory *jwtPkg.JWTFactory
}

func NewJWTTokenGenerator(factory *jwtPkg.JWTFactory) *JWTTokenGenerator {
	return &JWTTokenGenerator{factory: factory}
}

func (g *JWTTokenGenerator) GenerateAccessToken(claims users.TokenClaims) (string, error) {
	jwtClaims := &jwtPkg.JWTClaims{
		Data: &jwtPkg.Data{
			ID:           claims.UserID,
			ContactType:  types.CONTACT_TYPE(claims.ContactType),
			ContactValue: claims.ContactValue,
		},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(claims.ExpiresAt),
		},
	}

	return g.factory.CreateJWT(jwtClaims)
}
