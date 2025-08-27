package model

type CreateRoomReq struct {
	Name string `json:"name"` // optional label
}

type CreateRoomRes struct {
	RoomID string `json:"room_id"`
}

type RoomJoinLeaveReq struct {
	UserID string `json:"user_id"`
}
