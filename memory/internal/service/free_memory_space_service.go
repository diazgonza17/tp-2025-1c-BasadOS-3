package service

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
)

func FreeMemorySpaceServiceFactory() *FreeMemorySpaceService { return newFreeMemorySpaceService() }

func newFreeMemorySpaceService() *FreeMemorySpaceService { return &FreeMemorySpaceService{} }

type FreeMemorySpaceService struct{}

func (service *FreeMemorySpaceService) Execute(_ context.Context, _ *contracts.MemoryProcessTerminationRequest) (*contracts.FreeMemorySpaceResponse, error) {
	mockResult := &contracts.FreeMemorySpaceResponse{
		Success: true,
	}
	return mockResult, nil
}
