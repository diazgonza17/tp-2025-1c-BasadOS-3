package contracts

type MemoryAvailabilityRequest struct {
	PID     int `json:"pid"`
	PcbSize int `json:"pcb_size"`
}
