package service

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
)

func GetMemorySpaceServiceFactory() *GetMemorySpaceService {
	return newGetMemorySpaceService()
}

func newGetMemorySpaceService() *GetMemorySpaceService {
	return &GetMemorySpaceService{}
}

type GetMemorySpaceService struct {
}

func (service *GetMemorySpaceService) Execute(_ context.Context, _ *contracts.MemoryAvailabilitySpace) (*contracts.MemoryAvailabilitySpace, error) {
	mockResult := &contracts.MemoryAvailabilitySpace{
		FreeSpace: 1024,
	}
	return mockResult, nil
}
