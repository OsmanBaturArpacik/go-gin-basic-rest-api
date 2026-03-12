package model

// ProcessResponse, API yanıtı (JSON) için kullanılacak modeldir.
type ProcessResponse struct {
	ID          int    `json:"id"`
	ProcessName string `json:"process_name"`
	IsAlive     bool   `json:"is_alive"`
	PID         int    `json:"pid"`
}
