package dto

type RetrieveInstructionsRequest struct {
	PID                 int    `json:"pid"`
	Line                int    `json:"line"`
	InstructionFileName string `json:"instructions_file_name"`
}
