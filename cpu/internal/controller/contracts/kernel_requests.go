package contracts

type DispatchRequest struct {
	PID                 int    `json:"pid"`
	PC                  int    `json:"pc"`
	InstructionFileName string `json:"instructions_file_name"`
}

type DispatchResponse struct {
	PID    int    `json:"pid"`
	PC     int    `json:"pc"`
	Reason string `json:"reason"`
}

type InterruptRequest struct {
	PID int `json:"pid"`
	PC  int `json:"pc"`
}
