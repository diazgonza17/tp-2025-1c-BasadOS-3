package dto

type InterruptRequest struct {
	PID       int    `json:"pid"`
	Interrupt string `json:"interrupt"`
}
