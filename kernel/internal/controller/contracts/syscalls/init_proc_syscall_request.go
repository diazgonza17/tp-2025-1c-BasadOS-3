package contracts

type InitProcSyscallRequest struct {
	PID      int    `json:"pid"`
	FileName string `json:"file_name"`
	Size     int    `json:"size"`
}
