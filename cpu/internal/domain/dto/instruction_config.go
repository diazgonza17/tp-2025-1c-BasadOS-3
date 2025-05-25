package dto

type InstructionConfig struct {
	PID       int      `json:"pid"`
	Operation string   `json:"operation"`
	Operands  []string `json:"operands"`
}
