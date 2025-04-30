package contracts

type DispatchProcessRequest struct {
	PID int `json:"pid"`
	PC  int `json:"pc"`
}
