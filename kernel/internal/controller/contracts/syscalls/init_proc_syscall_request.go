package contracts

type InitProcSyscallRequest struct {
	FileName string `json:"file_name"`
	Size     int    `json:"size"`
}
