package ws

import (
	"encoding/json"
	"errors"
	"github.com/dinhtatuanlinh/simple-chat/internal/policy"
	"strings"
	"time"

	"github.com/dinhtatuanlinh/simple-chat/internal/model"
	"github.com/dinhtatuanlinh/simple-chat/internal/validation"
	"github.com/gorilla/websocket"
)

const (
	// Time allowed to read the next message from the peer.
	readWait = 60 * time.Second
	// Time allowed to write a message to the peer.
	writeWait = 10 * time.Second
	// Send pings to peer with this period. Must be less than readWait.
	pingPeriod = 20 * time.Second
	// Maximum message size we’ll accept from the peer (also set via SetReadLimit).
	maxMessageSize = 64 * 1024
)

type Client struct {
	id   string
	conn *websocket.Conn
	hub  *Hub
	// Outbound messages queued for this client.
	send chan []byte
}

func NewClient(id string, conn *websocket.Conn, hub *Hub) *Client {
	return &Client{
		id:   id,
		conn: conn,
		hub:  hub,
		send: make(chan []byte, 256),
	}
}

// readPump runs in a single goroutine for each client.
// It reads messages from the WebSocket and hands them to the Hub.
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(readWait))
	c.conn.SetPongHandler(func(string) error {
		// When we receive a pong, extend read deadline.
		return c.conn.SetReadDeadline(time.Now().Add(readWait))
	})

	for {
		// receive message
		mt, data, err := c.conn.ReadMessage()
		if err != nil {
			// Normal close or network error ends the loop
			return
		}

		if mt != websocket.TextMessage {
			// We only accept text (JSON) here
			continue
		}
		var in model.InMessage
		if err := json.Unmarshal(data, &in); err != nil {
			continue
		}
		// Apply the SAME validation as HTTP:
		if err := validateInMessage(in); err != nil {
			// optionally send an error frame to client, then continue or close.
			continue
		}
		// inside the for loop after json.Unmarshal(data, &in)
		if in.RoomID != "" {
			// room chat
			c.hub.RouteRoom(c.id, in)
			continue
		}
		// Direct messaging
		if in.To != "" {
			c.hub.RouteDirect(c.id, in)
		}
	}
}

// writePump runs in its own goroutine for each client.
// It sends queued messages and periodic pings to keep the connection alive.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			// Set a write deadline for robustness
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub closed the channel; notify and exit
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			// Write the message as a text frame
			// send message
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			// Send a ping; if peer is dead, this will fail and close the connection
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
func now() time.Time { return time.Now().UTC() }

func validateInMessage(in model.InMessage) error {
	// reuse validator and business checks
	if err := validation.V.Struct(in); err != nil {
		return err
	}
	if err := validation.ValidateMessageText(strings.TrimSpace(in.Text)); err != nil {
		return err
	}
	if len(in.Attachments) > policy.MaxAttachments {
		return errors.New("too many attachments")
	}
	if len(in.MentionUserIDs) > policy.MaxMentions {
		return errors.New("too many mentions")
	}
	for _, a := range in.Attachments {
		if err := validation.ValidateAttachmentsMimeAndSize(validation.WSAttachment{InAttachment: a}); err != nil {
			return err
		}
	}
	return nil
}
