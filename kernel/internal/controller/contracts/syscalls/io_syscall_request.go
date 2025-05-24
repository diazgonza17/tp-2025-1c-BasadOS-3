package contracts

type IoSyscallRequest struct {
	PID                int    `json:"pid"`
	DeviceName         string `json:"device_name"`
	TimeInMilliseconds int    `json:"time_in_milliseconds"`
}
