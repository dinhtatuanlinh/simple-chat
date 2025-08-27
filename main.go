package main

import (
	"context"
	httpapi "github.com/dinhtatuanlinh/simple-chat/internal/http"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/dinhtatuanlinh/simple-chat/internal/ws"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	hub := ws.NewHub()
	go hub.Run()

	// WebSocket endpoint
	r.GET("/ws", ws.Handler(hub))

	// Admin notify API (no authentication)
	ah := httpapi.NewAdminHandler(hub)
	r.POST("/admin/notify", ah.NotifyOne)
	r.POST("/admin/notify/batch", ah.NotifyMany)

	// ...
	httpapiRoom := httpapi.NewRoomHandler(hub)
	r.POST("/rooms", httpapiRoom.Create)
	r.POST("/rooms/:room_id/join", httpapiRoom.Join)
	r.POST("/rooms/:room_id/leave", httpapiRoom.Leave)
	// ...

	r.GET("/health", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	srv := &http.Server{Addr: ":8080", Handler: r}

	go func() {
		log.Println("listening on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
