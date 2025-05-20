package dto

type InstructionConfig struct {
	PID       int      `json:"pid"`
	Operation string   `json:"operation"`
	Operands  []string `json:"operands"`
}

type DispatchMessage struct {
	Message string `json:"Message"`
}
type InterruptMessage struct {
	Message string `json:"Message"`
}
