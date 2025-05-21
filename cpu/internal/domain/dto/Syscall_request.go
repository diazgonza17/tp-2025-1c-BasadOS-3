package dto

type SyscallRequest struct {
	PID     int    `json:"pid"`
	Message string `json:"message"` // TODO: modificarlo a enum
}
