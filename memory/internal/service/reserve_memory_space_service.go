package service

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
)

func ReserveMemoryServiceFactory() *ReserveMemoryService {
	return newReserveMemoryService()
}

func newReserveMemoryService() *ReserveMemoryService {
	return &ReserveMemoryService{}
}

type ReserveMemoryService struct {
}

func (service *ReserveMemoryService) Execute(_ context.Context, _ *contracts.MemoryAvailabilityRequest) (*contracts.MemoryAvailabilityResponse, error) {
	mockResult := &contracts.MemoryAvailabilityResponse{
		IsAvailable: true,
	}
	return mockResult, nil
}
