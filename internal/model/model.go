package model

import "time"

// RegisterRequest — тело запроса POST /nodes
type RegisterRequest struct {
	UserID    string `json:"user_id"`
	DeviceID  string `json:"device_id"`
	PublicKey string `json:"public_key"`
}

// RegisterResponse — ответ POST /nodes
type RegisterResponse struct {
	UserID   string `json:"user_id"`
	DeviceID string `json:"device_id"`
	Status   string `json:"status"`
}

// Node — один узел в ответе GET /nodes/{user_id}
type Node struct {
	DeviceID  string    `json:"device_id"`
	PublicKey string    `json:"public_key"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserNodesResponse — ответ GET /nodes/{user_id}
type UserNodesResponse struct {
	UserID string `json:"user_id"`
	Nodes  []Node `json:"nodes"`
}

// ErrorResponse — ответ при ошибке
type ErrorResponse struct {
	Error string `json:"error"`
}
