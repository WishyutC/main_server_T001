package server

import (
	"github.com/gin-gonic/gin"

	"main_server_T001/internal/database"
	"main_server_T001/internal/routes"
)

func Start() {

	database.Connect()

	router := gin.Default()

	routes.Register(router)

	router.Run(":8080")

}