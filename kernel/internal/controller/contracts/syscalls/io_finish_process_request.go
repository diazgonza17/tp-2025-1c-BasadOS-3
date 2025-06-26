package contracts

type IoFinishProcessRequest struct {
	PID int `json:"pid"`
	PC  int `json:"pc"`
}
