package handlers

import (
	"net/http"

	"main_server_T001/internal/database"
	"main_server_T001/internal/models"
	"main_server_T001/internal/utils"

	"github.com/gin-gonic/gin"

	"golang.org/x/crypto/bcrypt"
)

func Login(c *gin.Context) {

	var req models.LoginRequest

	// Parse JSON safely
	if err := c.BindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid json",
		})
		return
	}

	var storedPassword string

	// LOGIN USE EMAIL 
	err := database.DB.QueryRow(

		"SELECT password FROM users WHERE email=$1",

		req.Email,

	).Scan(&storedPassword)

	if err != nil {

		c.JSON(http.StatusUnauthorized, gin.H{
			"status": "user not found",
		})
		return
	}

	// BCRYPT COMPARE
	err = bcrypt.CompareHashAndPassword(

		[]byte(storedPassword),

		[]byte(req.Password),
	)

	//token verify
	token, err := utils.GenerateToken(req.Email)

	if err != nil {

		c.JSON(500, gin.H{
			"error": "token failed",
		})

		return
	}

	c.JSON(200, gin.H{

		"status": "login success",

		"token": token,
	})
	
	if err != nil {

		c.JSON(http.StatusUnauthorized, gin.H{
			"status": "wrong password",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{

		"status": "login success",
	})
}