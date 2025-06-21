package contracts

type DumpMemorySyscallRequest struct {
	PID int `json:"pid"`
	PC  int `json:"pc"`
}
