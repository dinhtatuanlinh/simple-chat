package httpapi

import (
	"math/rand/v2"
	"net/http"
	"strings"

	"github.com/dinhtatuanlinh/simple-chat/internal/model"
	"github.com/dinhtatuanlinh/simple-chat/internal/ws"
	"github.com/gin-gonic/gin"
)

type RoomHandler struct {
	Hub *ws.Hub
}

func NewRoomHandler(h *ws.Hub) *RoomHandler { return &RoomHandler{Hub: h} }

// Simple random room id generator (readable). Replace with UUID in prod if you like.
func newRoomID() string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	for i := range b {
		b[i] = alphabet[rand.IntN(len(alphabet))]
	}
	return string(b)
}

// POST /rooms  body: {"name":"Team A"}  ->  {"room_id":"ABCD1234"}
func (h *RoomHandler) Create(c *gin.Context) {
	var req model.CreateRoomReq
	if err := c.ShouldBindJSON(&req); err != nil {
		// even if no body, we can still create
	}

	roomID := newRoomID()
	h.Hub.CreateRoom(roomID)
	c.JSON(http.StatusOK, model.CreateRoomRes{RoomID: roomID})
}

// POST /rooms/:room_id/join  body: {"user_id":"alice"}
func (h *RoomHandler) Join(c *gin.Context) {
	roomID := strings.TrimSpace(c.Param("room_id"))
	var req model.RoomJoinLeaveReq
	if err := c.ShouldBindJSON(&req); err != nil || roomID == "" || strings.TrimSpace(req.UserID) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "`room_id` param and body.user_id required"})
		return
	}
	h.Hub.JoinRoom(roomID, strings.TrimSpace(req.UserID))
	c.JSON(http.StatusOK, gin.H{"status": "joined"})
}

// POST /rooms/:room_id/leave  body: {"user_id":"alice"}
func (h *RoomHandler) Leave(c *gin.Context) {
	roomID := strings.TrimSpace(c.Param("room_id"))
	var req model.RoomJoinLeaveReq
	if err := c.ShouldBindJSON(&req); err != nil || roomID == "" || strings.TrimSpace(req.UserID) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "`room_id` param and body.user_id required"})
		return
	}
	h.Hub.LeaveRoom(roomID, strings.TrimSpace(req.UserID))
	c.JSON(http.StatusOK, gin.H{"status": "left"})
}
