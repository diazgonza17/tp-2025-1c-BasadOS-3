package dto

type ReserveMemorySpaceRequest struct {
	*PidDto
	PcbSize              int    `json:"pcb_size"`
	InstructionsFileName string `json:"instructions_file_name"`
}
