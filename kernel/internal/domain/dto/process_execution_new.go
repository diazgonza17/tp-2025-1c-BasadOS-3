package dto

type ProcessExecutionNew struct {
	PID    int    `json:"pid"`
	PC     int    `json:"pc"`
	Reason string `json:"reason"`
}
