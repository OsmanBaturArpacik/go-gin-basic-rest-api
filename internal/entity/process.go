package entity

// Process, veritabanındaki "processes" tablosunu temsil eder.
type Process struct {
	ID          int    `json:"id" db:"id"`
	ProcessName string `json:"process_name" db:"process_name"`
	IsAlive     bool   `json:"is_alive" db:"is_alive"`
	PID         int    `json:"pid" db:"pid"`
}
