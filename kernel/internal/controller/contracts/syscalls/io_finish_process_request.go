package contracts

type IoFinishProcessRequest struct {
	DeviceName string `json:"device_name"`
	PID        int    `json:"pid"`
	PC         int    `json:"pc"`
}
