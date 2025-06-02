package contracts

type PIDRequest struct {
	PID                  int    `json:"pid"`
	InstructionsFileName string `json:"instructions_file_name,omitempty"`
}
