package handlers

import (
	"net/http"
	"main_server_T001/internal/models"
	"main_server_T001/internal/database"

	"github.com/gin-gonic/gin"
)


func Login(c *gin.Context) {

	var req models.LoginRequest

	c.BindJSON(&req)

	var storedPassword string

	err := database.DB.QueryRow(

		"SELECT password FROM users WHERE username=$1",

		req.Username,

	).Scan(&storedPassword)

	if err != nil {

		c.JSON(http.StatusUnauthorized, gin.H{

			"status": "user not found",
		})

		return
	}

	if req.Password != storedPassword {

		c.JSON(http.StatusUnauthorized, gin.H{

			"status": "wrong password",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{

		"status": "login success",
	})
}