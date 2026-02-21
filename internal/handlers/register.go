package handlers

import (
	"log"
	"net/http"

	"main_server_T001/internal/database"
	"main_server_T001/internal/models"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {

	var req models.RegisterRequest

	err := c.BindJSON(&req)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid json",
		})

		return
	}

	_, err = database.DB.Exec(

		"INSERT INTO users(username, password) VALUES($1,$2)",

		req.Username,

		req.Password,
	)

	if err != nil {

		log.Println("DATABASE ERROR:", err)

		c.JSON(http.StatusBadRequest, gin.H{

			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{

		"status": "registered",
	})
}