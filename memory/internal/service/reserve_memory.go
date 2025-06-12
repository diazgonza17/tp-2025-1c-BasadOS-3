package service

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
)

func ReserveMemorySpaceServiceFactory() *ReserveMemorySpaceService {
	return newReserveMemorySpaceService()
}

func newReserveMemorySpaceService() *ReserveMemorySpaceService {
	return &ReserveMemorySpaceService{}
}

type ReserveMemorySpaceService struct {
}

func (service *ReserveMemorySpaceService) Execute(_ context.Context, _ *contracts.MemorySpaceAvailabilityRequest) (*contracts.MemorySpaceAvailabilityResponse, error) {
	mockResult := &contracts.MemorySpaceAvailabilityResponse{
		IsAvailable: true,
	}
	return mockResult, nil
}
