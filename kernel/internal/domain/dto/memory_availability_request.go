package dto

type MemoryAvailabilityRequest struct {
	PID                 int    `json:"pid"`
	PcbSize             int    `json:"pcb_size"`
	InstructionFilePath string `json:"instruction_file_path"`
}
