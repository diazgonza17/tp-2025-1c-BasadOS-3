package contracts

type IORequest struct {
	PID  int `json:"pid"`
	Time int `json:"time"`
	// Origin int `json:"from"`
}
