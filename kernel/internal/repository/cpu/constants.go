package repository

import "time"

const className = "CpuRespository"

// Url
const (
	cpuDispatchUrl         = "/dispatch"
	cpuInterruptUrl        = "/interrupt"
	cpuSuspendedProcessUrl = "/delete-process-info"
)

// Errors
const (
	cpuRepositoryErrorTitle    = "cpu repository error"
	dispatchProcessErrorDetail = "failed to send process to cpu"
)

const (
	generalTimeOut = 60 * time.Second
)
