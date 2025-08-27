package ws

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/dinhtatuanlinh/simple-chat/internal/model"
)

type Hub struct {
	mu         sync.RWMutex
	clients    map[string]*Client // user_id -> client
	register   chan *Client
	unregister chan *Client
	direct     chan model.OutMessage // direct user->user
	// rooms
	rooms     map[string]map[string]struct{} // room_id -> set(user_id)
	userRooms map[string]map[string]struct{} // user_id -> set(room_id)
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		register:   make(chan *Client, 8192),
		unregister: make(chan *Client, 8192),
		direct:     make(chan model.OutMessage, 65536),
		rooms:      make(map[string]map[string]struct{}),
		userRooms:  make(map[string]map[string]struct{}),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			h.clients[c.id] = c
			h.mu.Unlock()

		case c := <-h.unregister:
			// remove from online map
			h.mu.Lock()
			if cur, ok := h.clients[c.id]; ok && cur == c {
				delete(h.clients, c.id)
			}
			// remove the user from all rooms they joined
			if rs, ok := h.userRooms[c.id]; ok {
				for roomID := range rs {
					if m, ok := h.rooms[roomID]; ok {
						delete(m, c.id)
						if len(m) == 0 {
							delete(h.rooms, roomID) // optional: auto cleanup empty room
						}
					}
				}
				delete(h.userRooms, c.id)
			}
			h.mu.Unlock()
			close(c.send)

		case msg := <-h.direct:
			h.mu.RLock()
			dst := h.clients[msg.To]
			h.mu.RUnlock()
			if dst != nil {
				b, _ := json.Marshal(msg)
				select {
				case dst.send <- b:
				default:
				}
			} else {
				// offline: store to DB later if you want guaranteed delivery
			}
		}
	}
}

// ---------- Rooms API (in-memory) ----------

// CreateRoom makes a room_id and returns it.
func (h *Hub) CreateRoom(roomID string) {
	h.mu.Lock()
	if _, ok := h.rooms[roomID]; !ok {
		h.rooms[roomID] = make(map[string]struct{})
	}
	h.mu.Unlock()
}

func (h *Hub) JoinRoom(roomID, userID string) {
	h.mu.Lock()
	// ensure room exists
	m, ok := h.rooms[roomID]
	if !ok {
		m = make(map[string]struct{})
		h.rooms[roomID] = m
	}
	m[userID] = struct{}{}

	ur, ok := h.userRooms[userID]
	if !ok {
		ur = make(map[string]struct{})
		h.userRooms[userID] = ur
	}
	ur[roomID] = struct{}{}
	h.mu.Unlock()
}

func (h *Hub) LeaveRoom(roomID, userID string) {
	h.mu.Lock()
	if m, ok := h.rooms[roomID]; ok {
		delete(m, userID)
		if len(m) == 0 {
			delete(h.rooms, roomID)
		}
	}
	if ur, ok := h.userRooms[userID]; ok {
		delete(ur, roomID)
		if len(ur) == 0 {
			delete(h.userRooms, userID)
		}
	}
	h.mu.Unlock()
}

// RouteRoom is called when a client sends a room message via WS.
func (h *Hub) RouteRoom(from string, in model.InMessage) {
	out := model.OutMessage{
		From:   from,
		RoomID: in.RoomID,
		Type:   choose(in.Type, "text"),
		Text:   in.Text,
		SentAt: now(),
	}
	h.BroadcastRoom(out)
}

// BroadcastRoom pushes an OutMessage to every online member of the room.
// (Includes sender; remove `if id == out.From` block if you don't want echo.)
func (h *Hub) BroadcastRoom(out model.OutMessage) {
	h.mu.RLock()
	members := h.rooms[out.RoomID]
	// snapshot receivers
	ids := make([]string, 0, len(members))
	for id := range members {
		ids = append(ids, id)
	}
	h.mu.RUnlock()

	b, _ := json.Marshal(out)
	for _, id := range ids {
		h.mu.RLock()
		dst := h.clients[id]
		h.mu.RUnlock()
		if dst == nil {
			continue // offline member
		}
		select {
		case dst.send <- b:
		default: /* drop slow */
		}
	}
}

// RouteDirect is called by clients after parsing incoming JSON.
func (h *Hub) RouteDirect(from string, in model.InMessage) {
	h.direct <- model.OutMessage{
		From:   from,
		To:     in.To,
		RoomID: in.RoomID,
		Type:   choose(in.Type, "text"),
		Text:   in.Text,
		SentAt: now(),
	}
}

func choose(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func (h *Hub) SendToUser(out model.OutMessage) bool {
	h.mu.RLock()
	dst := h.clients[out.To]
	h.mu.RUnlock()
	if dst == nil {
		return false // user offline (or not connected)
	}
	b, _ := json.Marshal(out)
	select {
	case dst.send <- b:
		return true // queued to socket writer
	default:
		return false // user's send queue is full (very slow client)
	}
}

// Send the same text to many users.
// Returns which user_ids were delivered, which were offline, and which were dropped due to backpressure.
func (h *Hub) SendSameToMany(from, text string, ids []string) (delivered, offline, dropped []string) {
	now := time.Now().UTC()

	for _, id := range ids {
		// find client
		h.mu.RLock()
		dst := h.clients[id]
		h.mu.RUnlock()

		if dst == nil {
			offline = append(offline, id)
			continue
		}

		out := model.OutMessage{
			From:   from,
			To:     id,
			Type:   "notification",
			Text:   text,
			SentAt: now,
		}
		b, _ := json.Marshal(out)

		select {
		case dst.send <- b:
			delivered = append(delivered, id)
		default:
			// user connected but send queue full
			dropped = append(dropped, id)
		}
	}
	return
}
