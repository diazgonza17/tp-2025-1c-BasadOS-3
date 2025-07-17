package repository

import "time"

const (
	kernelRepositoryClass = "KernelRepository"
	memoryRepositoryClass = "MemoryRepository"
)

// URLs
const (
	getProcessPagesInfo = "/pid/frame"
	readUserMemoryUrl   = "/user-memory/read"
)

// TimeOuts
const (
	memoryGeneralTimeOut = 60 * time.Second
)
