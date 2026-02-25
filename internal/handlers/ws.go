package handlers

import (
	"log"
	"net/http"

	"main_server_T001/internal/database"
	"main_server_T001/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{

	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func WebSocketHandler(c *gin.Context) {

	tokenString := c.Query("token")

	if tokenString == "" {

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "missing token",
		})
		return
	}

	// verify JWT

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {

		return utils.SecretKey, nil
	})

	if err != nil || !token.Valid {

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid token",
		})
		return
	}

	claims := token.Claims.(jwt.MapClaims)

	email := claims["email"].(string)

	ip := c.ClientIP()

	// ✅ INSERT CONNECTION LOG

	var logID int

	err = database.DB.QueryRow(

		`INSERT INTO connection_logs 
		(user_email, ip_address, status) 
		VALUES ($1, $2, 'online') 
		RETURNING id`,

		email,
		ip,
	).Scan(&logID)

	if err != nil {

		log.Println("DB INSERT ERROR:", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "database failed",
		})

		return
	}

	log.Printf("WS CONNECTED | email=%s | ip=%s\n", email, ip)

	// upgrade

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)

	if err != nil {

		log.Println("Upgrade error:", err)
		return
	}

	// listen

	for {

		_, msg, err := conn.ReadMessage()

		if err != nil {

			log.Printf("WS DISCONNECTED | email=%s | ip=%s\n", email, ip)

			// ✅ UPDATE DISCONNECT LOG

			database.DB.Exec(

				`UPDATE connection_logs
				SET disconnected_at = CURRENT_TIMESTAMP(0),
				status = 'offline'
				WHERE id = $1`,

				logID,
			)

			break
		}

		log.Printf("WS MESSAGE | %s | %s\n", email, string(msg))
	}
}