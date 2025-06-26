package contracts

type InitProcSyscallRequest struct {
	PID      int    `json:"pid"`
	PC       int    `json:"pc"`
	FileName string `json:"file_name"`
	Size     int    `json:"size"`
}
