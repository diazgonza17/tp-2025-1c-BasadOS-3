package service

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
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

func (service *GetMemorySpaceService) Execute(_ context.Context) (*contracts.MemoryAvailableSpaceResponse, error) {
	realMemory := shared.GetRealMemory()
	result := &contracts.MemoryAvailableSpaceResponse{
		AvailableSpace: realMemory.GetAvailableSpace(),
	}
	return result, nil
}
