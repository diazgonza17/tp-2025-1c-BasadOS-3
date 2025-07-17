package repository

import "time"

const (
	className                  = "MemoryRepository"
	memoryRepositoryErrorTitle = "Memory repository error"
)

const (
	releaseSpaceUrl     = "/release-space"
	reserveSpaceUrl     = "/reserve-space"
	suspendedProcessUrl = "/suspended-process"
	dumpMemoryUrl       = "/dump"
)

const (
	generalTimeOut = 60 * time.Second
)
