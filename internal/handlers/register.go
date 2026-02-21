package handlers

import (
	"log"
	"net/http"
	"strings"

	"main_server_T001/internal/database"
	"main_server_T001/internal/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *gin.Context) {

	var req models.RegisterRequest

	if err := c.BindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid json",
		})
		return
	}

	// ✅ VALIDATION BLOCK (NEW)
	if strings.TrimSpace(req.Email) == "" ||
		strings.TrimSpace(req.Username) == "" ||
		strings.TrimSpace(req.Password) == "" {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "email, username, and password required",
		})
		return
	}

	// HASH PASSWORD
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {

		log.Println(err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "hash failed",
		})
		return
	}

	// INSERT
	_, err = database.DB.Exec(

		"INSERT INTO users(username,email,password) VALUES($1,$2,$3)",

		req.Username,
		req.Email,
		string(hashedPassword),
	)

	if err != nil {

		log.Println(err)

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "registered",
	})
}