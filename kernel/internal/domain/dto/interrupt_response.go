package dto

type InterruptResponse struct {
	PID    int  `json:"pid"`
	PC     int  `json:"pc"`
	Result bool `json:"result"`
}
