package dto

// TODO: pensar mejor nombre al struct y al archivo
type IORequestDto struct {
	PID  int `json:"pid"`
	Time int `json:"time"`
	// Origin int `json:"from"`
}
