package adapters

import (
	"github.com/DoWithLogic/golang-clean-architecture/internal/app/users"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/encryptions"
)

var _ users.PasswordHasher = (*SHA256PasswordHasher)(nil)

// SHA256PasswordHasher adapts pkg/encryptions.Crypto to the domain PasswordHasher port.
type SHA256PasswordHasher struct {
	crypto *encryptions.Crypto
}

func NewSHA256PasswordHasher(crypto *encryptions.Crypto) *SHA256PasswordHasher {
	return &SHA256PasswordHasher{crypto: crypto}
}

func (h *SHA256PasswordHasher) Hash(plain string) string {
	return h.crypto.EncodeSHA256(plain)
}
