package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/dinhtatuanlinh/simple-chat/internal/model"
	"github.com/dinhtatuanlinh/simple-chat/internal/ws"
	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	Hub *ws.Hub
}

func NewAdminHandler(h *ws.Hub) *AdminHandler {
	return &AdminHandler{Hub: h}
}

// POST /admin/notify
func (h *AdminHandler) NotifyOne(c *gin.Context) {
	var req model.AdminSendReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}

	req.To = strings.TrimSpace(req.To)
	req.Text = strings.TrimSpace(req.Text)
	if req.To == "" || req.Text == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "`to` and `text` are required"})
		return
	}

	out := model.OutMessage{
		From:   "system",
		To:     req.To,
		Type:   "notification",
		Text:   req.Text,
		SentAt: time.Now().UTC(),
	}

	ok := h.Hub.SendToUser(out)
	if ok {
		c.JSON(http.StatusOK, gin.H{"status": "delivered"})
	} else {
		c.JSON(http.StatusAccepted, gin.H{"status": "offline_or_dropped"})
	}
}

// POST /admin/notify/batch
// Body: {"to":["alice","bob","carol"], "text":"same message"}
func (h *AdminHandler) NotifyMany(c *gin.Context) {
	var req model.AdminSendManyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}
	// Clean input
	req.Text = strings.TrimSpace(req.Text)
	filtered := make([]string, 0, len(req.To))
	seen := map[string]struct{}{}
	for _, id := range req.To {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		} // dedupe
		seen[id] = struct{}{}
		filtered = append(filtered, id)
	}
	if len(filtered) == 0 || req.Text == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "`to` (non-empty) and `text` are required"})
		return
	}

	delivered, offline, dropped := h.Hub.SendSameToMany("system", req.Text, filtered)
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"delivered": delivered,
		"offline":   offline,
		"dropped":   dropped,
	})
}

// optional tiny helper; or inline time.Now().UTC() above
func (h *AdminHandler) NowUTC() (t time.Time) { return time.Now().UTC() }
