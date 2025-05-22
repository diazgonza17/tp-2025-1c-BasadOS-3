package service

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
)

func FreeMemoryServiceFactory() *FreeMemoryService { return newFreeMemoryService() }

func newFreeMemoryService() *FreeMemoryService { return &FreeMemoryService{} }

type FreeMemoryService struct{}

func (service *FreeMemoryService) Execute(_ context.Context, _ *contracts.MemoryProcessTerminationRequest) (*contracts.FreeMemoryResponse, error) {
	mockResult := &contracts.FreeMemoryResponse{
		Success: true,
	}
	return mockResult, nil
}
