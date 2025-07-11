package contracts

type ResumeProcessResponse struct {
	PID     int    `json:"pid"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}
