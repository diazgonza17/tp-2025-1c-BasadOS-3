package contracts

import "github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"

type DumpMemorySyscallRequest struct {
	*dto.PidDto
	PC int `json:"pc"`
}

type DumpMemoryFinalizationRequest struct {
	*dto.PidDto
	Success bool `json:"success"`
}
