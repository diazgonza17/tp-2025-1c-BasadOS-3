package contracts

type ExitProcSyscallRequest struct {
	PID int `json:"pid"`
	PC  int `json:"pc"`
}
