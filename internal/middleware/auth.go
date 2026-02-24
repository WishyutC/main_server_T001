package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var SecretKey = []byte("CHANGE_THIS_TO_LONG_RANDOM_SECRET")

func AuthRequired() gin.HandlerFunc {

	return func(c *gin.Context) {

		tokenString := c.GetHeader("Authorization")

		if tokenString == "" {

			c.JSON(http.StatusUnauthorized, gin.H{

				"error": "no token",
			})

			c.Abort()

			return
		}

		token, err := jwt.Parse(

			tokenString,

			func(token *jwt.Token) (interface{}, error) {

				return SecretKey, nil
			},
		)

		if err != nil || !token.Valid {

			c.JSON(http.StatusUnauthorized, gin.H{

				"error": "invalid token",
			})

			c.Abort()

			return
		}

		c.Next()
	}
}