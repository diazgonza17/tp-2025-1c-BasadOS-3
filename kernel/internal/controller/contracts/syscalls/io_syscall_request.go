package contracts

type IoSyscallRequest struct {
	PID                int    `json:"pid"`
	PC                 int    `json:"pc"`
	DeviceName         string `json:"device_name"`
	TimeInMilliseconds int    `json:"time_in_millis"`
}
