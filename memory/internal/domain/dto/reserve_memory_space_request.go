package dto

type ReserveMemorySpaceRequest struct {
	*PIDDto
	PcbSize              int    `json:"pcb_size"`
	InstructionsFileName string `json:"instructions_file_name"`
}
