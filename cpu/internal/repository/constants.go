package repository

const (
	kernelRepositoryClass = "KernelRepository"
	memoryRepositoryClass = "MemoryRepository"
)

// URLs
const (
	getProcessPagesInfo = "/pid/frame"
	readUserMemoryUrl   = "/user-memory/read"
	writeUserMemoryUrl  = "/user-memory/write"
	instructionUrl      = "/pid/instructions"
	instructionLineUrl  = "/pid/instruction-line"
)
