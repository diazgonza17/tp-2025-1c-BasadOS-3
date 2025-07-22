package repository

import "time"

const (
	kernelRepositoryClass = "KernelRepository"
	memoryRepositoryClass = "MemoryRepository"
)

// URLs
const (
	getProcessPagesInfo      = "/pid/frame"
	readUserMemoryUrl        = "/user-memory/read"
	writeUserMemoryUrl       = "/user-memory/write"
	instructionUrl           = "/pid/instructions"
	instructionLineUrl       = "/pid/instruction-line"
	interruptConfirmationUrl = "/interrupt-confirmation"
)

// TimeOuts
const (
	memoryGeneralTimeOut = 60 * time.Second
)
