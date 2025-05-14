package contracts

type IoSyscallRequest struct {
	PID               int    `json:"pid"`
	DeviceName        string `json:"device_name"`
	MillisecondsToUse int    `json:"time_to_use"`
}
