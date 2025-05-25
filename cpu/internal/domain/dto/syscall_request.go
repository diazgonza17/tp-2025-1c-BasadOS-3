package dto

type SyscallRequest struct {
	PID     int    `json:"pid"`
	Message string `json:"message"`
	*IoSyscallRequest
	*InitProcessRequest
}

type IoSyscallRequest struct {
	IoDeviceName string `json:"io_device_name"`
	TimeInMillis int64  `json:"time_in_millis"`
}

type InitProcessRequest struct {
	FileName string `json:"file_name"`
	Size     int    `json:"size"`
}
