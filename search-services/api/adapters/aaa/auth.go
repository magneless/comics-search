package aaa

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"comics-search/api/adapters/aaa/jwt"
	"comics-search/api/core"
)

const secretKey = "something secret here"
const adminRole = "superuser"

type AAA struct {
	users    map[string]string
	tokenTTL time.Duration
	log      *slog.Logger
}

func New(tokenTTL time.Duration, log *slog.Logger) (AAA, error) {
	const adminUser = "ADMIN_USER"
	const adminPass = "ADMIN_PASSWORD"
	user, ok := os.LookupEnv(adminUser)
	if !ok {
		return AAA{}, fmt.Errorf("could not get admin user from enviroment")
	}
	password, ok := os.LookupEnv(adminPass)
	if !ok {
		return AAA{}, fmt.Errorf("could not get admin password from enviroment")
	}

	return AAA{
		users:    map[string]string{user: password},
		tokenTTL: tokenTTL,
		log:      log,
	}, nil
}

func (a AAA) Login(name, password string) (string, error) {
	if pas, exists := a.users[name]; !exists || pas != password {
		return "", core.ErrNotFound
	}
	return jwt.CreateToken(a.tokenTTL, adminRole, secretKey)
}

func (a AAA) Verify(tokenString string) error {
	return jwt.CheckToken(tokenString, adminRole, secretKey)
}
