package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{

	CheckOrigin: func(r *http.Request) bool {

		return true

	},
}

func WebSocketHandler(c *gin.Context) {

	ip := c.ClientIP()

	log.Println("Device connecting from:", ip)

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)

	if err != nil {

		log.Println("Upgrade failed:", err)

		return

	}

	log.Println("Device CONNECTED:", ip)

	for {

		_, msg, err := conn.ReadMessage()

		if err != nil {

			log.Println("Device disconnected:", ip)

			break

		}

		log.Println("Message from", ip, ":", string(msg))

	}
}