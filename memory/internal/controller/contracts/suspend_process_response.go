package contracts

type SuspendProcessResponse struct {
	PID     int    `json:"pid"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}
