package ws

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// IMPORTANT: In production, replace this with a strict check:
	// CheckOrigin: func(r *http.Request) bool {
	//   origin := r.Header.Get("Origin")
	//   return origin == "https://yourdomain.com"
	// },
	CheckOrigin: func(r *http.Request) bool { return true },
}

func Handler(hub *Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Query("user_id")
		if userID == "" {
			c.String(http.StatusBadRequest, "user_id is required")
			return
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			// upgrade failed
			return
		}
		// Optional low-level TCP/HTTP tunings:
		conn.SetReadLimit(64 * 1024) // max incoming message size (64KB)

		client := NewClient(userID, conn, hub)

		// register before starting pumps
		hub.register <- client

		// Start the pumps:
		// writePump must run in its own goroutine (it blocks on send queue + ticker)
		go client.writePump()
		client.readPump() // run in this goroutine
	}
}
