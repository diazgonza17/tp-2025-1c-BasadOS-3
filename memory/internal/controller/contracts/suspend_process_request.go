package contracts

import "github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"

type SuspendProcessRequest struct {
	*dto.PidDto
}

type SuspendProcessResponse struct {
	PID     int    `json:"pid"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}
