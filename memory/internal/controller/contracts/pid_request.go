package contracts

type PIDRequest struct {
	PID                  string `json:"pid"`
	InstructionsFileName string `json:"instructions_file_name,omitempty"`
}
