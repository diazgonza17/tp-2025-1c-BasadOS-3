package repository

import "time"

const className = "CpuRespository"

const defaultSecondsTimeout = 5 * time.Second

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
