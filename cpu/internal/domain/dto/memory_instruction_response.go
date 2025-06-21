package dto

type MemoryInstructionsResponse struct {
	RawInstructions []string `json:"instructions"`
}

type MemoryRawInstructionResponse struct {
	RawInstruction string `json:"instruction"`
}
