package dto

type RetrieveInstructionsRequest struct {
	PID                 int    `json:"pid"`
	InstructionFileName string `json:"instruction_file_name"`
}
