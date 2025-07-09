package contracts

import "github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"

type FreeMemorySpaceRequest struct {
	*dto.PIDDto
}

type FreeMemorySpaceResponse struct {
	Success bool `json:"success"`
}
