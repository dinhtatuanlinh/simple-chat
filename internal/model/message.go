package model

import "time"

type InAttachment struct {
	Kind        string  `json:"kind" validate:"required,oneof=image video file"`
	URL         string  `json:"url" validate:"required,url"`
	Filename    *string `json:"filename,omitempty" validate:"omitempty,max=255"`
	ContentType *string `json:"content_type,omitempty"`
	Bytes       *int64  `json:"bytes,omitempty" validate:"omitempty,gte=1"`
	Width       *int    `json:"width,omitempty" validate:"omitempty,gte=1,lte=10000"`
	Height      *int    `json:"height,omitempty" validate:"omitempty,gte=1,lte=10000"`
	DurationMS  *int    `json:"duration_ms,omitempty" validate:"omitempty,gte=1,lte=24_000_000"` // 6h
}

//	type InMessage struct {
//		To     string `json:"to"`      // receiver user_id
//		Text   string `json:"text"`    // message content
//		RoomID string `json:"room_id"` // optional: for group chat later
//		Type   string `json:"type"`    // "text" (extensible)
//	}
type InMessage struct {
	To             string         `json:"to"` // receiver user_id
	RoomID         string         `json:"room_id" validate:"required"`
	ThreadRootID   *int64         `json:"thread_root_id,omitempty" validate:"omitempty,gt=0"`
	Text           string         `json:"text" validate:"omitempty"` // we'll enforce rune length separately
	Type           string         `json:"type" validate:"required,oneof=text"`
	Attachments    []InAttachment `json:"attachments,omitempty" validate:"max=5,dive"`
	MentionUserIDs []int64        `json:"mention_user_ids,omitempty" validate:"max=10,dive,gt=0"`
	ClientID       *string        `json:"client_id,omitempty" validate:"omitempty,uuid4"` // for idempotency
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
