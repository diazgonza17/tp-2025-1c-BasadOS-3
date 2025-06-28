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

func (service *GetMemorySpaceService) Execute(_ context.Context) (*contracts.MemoryFreeSpaceResponse, error) {
	realMemory := shared.GetRealMemory()
	result := &contracts.MemoryFreeSpaceResponse{
		AvailableSpace: realMemory.GetAvailableSpace(),
	}
	return result, nil
}
