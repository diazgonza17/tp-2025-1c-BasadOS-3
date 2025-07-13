package contracts

import "github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"

type MemorySpaceAvailabilityRequest struct {
	*dto.ReserveMemorySpaceRequest
}

type MemorySpaceAvailabilityResponse struct {
	IsAvailable bool `json:"is_available"`
}
