package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func CreateToken(ttl time.Duration, adminRole string, secretKey string) (string, error) {
	claims := jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
		Subject:   adminRole,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secretKey))
}

func CheckToken(tokenString string, adminRole string, secretKey string) error {
	token, err := jwt.Parse(
		tokenString,
		func(token *jwt.Token) (any, error) {
			return []byte(secretKey), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)

	if err != nil {
		return err
	}
	if !token.Valid {
		return errors.New("invalid token")
	}
	subject, err := token.Claims.GetSubject()
	if err != nil {
		return errors.New("invalid token")
	}
	if subject != adminRole {
		return errors.New("not authorized")
	}

	return nil
}
