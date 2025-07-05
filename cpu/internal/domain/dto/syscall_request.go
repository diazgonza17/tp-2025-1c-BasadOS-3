package dto

type SyscallRequest struct {
	PID     int    `json:"pid"`
	PC      int    `json:"pc"`
	Message string `json:"message"`
	*IoSyscallRequest
	*InitProcessRequest
}

type IoSyscallRequest struct {
	IoDeviceName string `json:"device_name"`
	TimeInMillis int64  `json:"time_in_millis"`
}

type InitProcessRequest struct {
	FileName string `json:"file_name"`
	Size     int    `json:"size"`
}

type InterruptConfirmationRequest struct {
	PID    int    `json:"pid"`
	PC     int    `json:"pc"`
	Reason string `json:"reason"`
}
