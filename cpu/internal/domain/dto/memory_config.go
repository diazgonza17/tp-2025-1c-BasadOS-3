package dto

type MemoryConfig struct {
	PID     int    `json:"pid"`
	Address int    `json:"address"`
	Value   string `json:"value,omitempty"`
}
