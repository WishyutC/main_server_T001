package routes

import (
	"github.com/gin-gonic/gin"
	"main_server_T001/internal/handlers"
)

func Register(router *gin.Engine) {

	router.GET("/", handlers.Home)

	router.GET("/ws", handlers.WebSocketHandler)
	
	router.POST("/register", handlers.Register)

	router.POST("/login", handlers.Login)

}