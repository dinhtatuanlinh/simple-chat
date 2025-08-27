package model

type AdminSendReq struct {
	To   string `json:"to"`   // user_id to receive the message
	Text string `json:"text"` // notification content
}

type AdminSendManyReq struct {
	To   []string `json:"to"`   // list of user_ids
	Text string   `json:"text"` // same text to all
}
