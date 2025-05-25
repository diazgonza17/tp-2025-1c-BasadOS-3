package contracts

type MemorySpaceAvailabilityRequest struct {
	PID     int `json:"pid"`
	PcbSize int `json:"pcb_size"`
}
