package repository

import "time"

const className = "CpuRespository"

const defaultSecondsTimeout = 5 * time.Second

// Url
const (
	cpuDispatchUrl  = "/dispatch"
	cpuInterruptUrl = "/interrupt"
)

// Errors
const (
	cpuRepositoryErrorTitle                = "cpu repository error"
	cpuRepositorySerializePayloadError     = "failed to serialize request payload"
	cpuRepositoryDesSerializeResponseError = "failed to deserialize response"
	dispatchProcessErrorDetail             = "failed to send process to cpu"
)
