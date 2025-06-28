package contracts

type InitProcSyscallRequest struct {
	ParentPID          int    `json:"pid"`
	ParentPC           int    `json:"pc"`
	NewProcessFileName string `json:"file_name"`
	NewProcessSize     int    `json:"size"`
}
