package model

import "time"

type InMessage struct {
	To     string `json:"to"`      // receiver user_id
	Text   string `json:"text"`    // message content
	RoomID string `json:"room_id"` // optional: for group chat later
	Type   string `json:"type"`    // "text" (extensible)
}

type OutMessage struct {
	From     string    `json:"from"`
	To       string    `json:"to,omitempty"`
	RoomID   string    `json:"room_id,omitempty"`
	Type     string    `json:"type"`
	Text     string    `json:"text"`
	SentAt   time.Time `json:"sent_at"`
	Delivery string    `json:"delivery,omitempty"` // e.g. "delivered", "queued"
}
