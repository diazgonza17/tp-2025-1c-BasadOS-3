package contracts

type InstructionResponse struct {
	Instruction string `json:"instruction"`
}

type InstructionsResponse struct {
	Instructions []string `json:"instructions"`
}
