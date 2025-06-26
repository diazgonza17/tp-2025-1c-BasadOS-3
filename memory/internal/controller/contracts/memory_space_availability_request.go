package contracts

type MemorySpaceAvailabilityRequest struct {
	PID                  int    `json:"pid"`
	PcbSize              int    `json:"pcb_size"`
	InstructionsFileName string `json:"instructions_file_name,omitempty"`
}
