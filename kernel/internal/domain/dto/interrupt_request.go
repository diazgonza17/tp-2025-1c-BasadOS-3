package dto

type InterruptRequest struct {
	PID              int    `json:"pid"`
	InterruptMessage string `json:"interrupt_message"`
}
