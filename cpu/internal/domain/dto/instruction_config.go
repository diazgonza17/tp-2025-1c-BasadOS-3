package dto

type InstructionConfig struct {
	PID           int    `json:"pid"`
	Operation     string `json:"operation"`
	FirstOperand  string `json:"first_operand"`
	SecondOperand string `json:"second_operand"`
}

func (instruction *InstructionConfig) IsEmpty() bool {
	return instruction.Operation == ""
}
