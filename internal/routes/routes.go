package routes

import (
	"github.com/gin-gonic/gin"
	"main_server_T001/internal/handlers"
	"main_server_T001/internal/middleware"
)

func Register(router *gin.Engine) {

	router.GET("/", handlers.Home)

	router.GET("/ws", handlers.WebSocketHandler)
	
	router.POST("/register", handlers.Register)

	router.POST("/login", handlers.Login)

	router.GET(

	"/protected",

	middleware.AuthRequired(),

	func(c *gin.Context) {

		c.JSON(200, gin.H{

			"message": "you are authorized",
		})
	},
)
}
