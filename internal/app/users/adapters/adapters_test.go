package adapters_test

import (
	"context"
	"testing"
	"time"

	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/adapters"
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users/entities"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/encryptions"
	jwtPkg "github.com/DoWithLogic/golang-clean-architecture/pkg/jwt"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/redis"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/types"
	"github.com/alicebob/miniredis"
	"github.com/stretchr/testify/require"
)

func TestSHA256PasswordHasher(t *testing.T) {
	crypto := encryptions.NewCrypto("test-secret")
	hasher := adapters.NewSHA256PasswordHasher(crypto)

	got := hasher.Hash("my-password")
	require.Equal(t, crypto.EncodeSHA256("my-password"), got)
	require.NotEmpty(t, got)
}

func TestJWTTokenGenerator(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	redisClient := redis.NewRedisClient(context.Background(), redis.RedisConfig{Addr: mr.Addr()})
	factory := jwtPkg.NewJWTFactory(
		jwtPkg.JWTConfig{Key: "jwt-signing-key", ExpiredInSecond: 3600},
		redis.NewRedisManager(redisClient),
	)

	gen := adapters.NewJWTTokenGenerator(factory)
	expiresAt := time.Now().Add(30 * time.Minute).Truncate(time.Second)

	token, err := gen.GenerateAccessToken(users.TokenClaims{
		UserID:       99,
		ContactType:  entities.ContactTypeEmail,
		ContactValue: "user@example.com",
		ExpiresAt:    expiresAt,
	})
	require.NoError(t, err)
	require.NotEmpty(t, token)

	claims, err := factory.VerifyJWT(context.Background(), token)
	require.NoError(t, err)
	require.Equal(t, int64(99), claims.Data.ID)
	require.Equal(t, types.CONTACT_TYPE_EMAIL, claims.Data.ContactType)
	require.Equal(t, "user@example.com", claims.Data.ContactValue)
	require.Equal(t, expiresAt.Unix(), claims.ExpiresAt.Time.Unix())
}
