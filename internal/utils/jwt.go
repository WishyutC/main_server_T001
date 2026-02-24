package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var SecretKey = []byte("CHANGE_THIS_TO_LONG_RANDOM_SECRET")

func GenerateToken(email string) (string, error) {

	claims := jwt.MapClaims{

		"email": email,

		"exp": time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(

		jwt.SigningMethodHS256,

		claims,
	)

	return token.SignedString(SecretKey)
}