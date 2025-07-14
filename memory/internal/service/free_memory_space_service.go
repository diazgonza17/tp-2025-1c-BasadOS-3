package service

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"
)

func FreeMemorySpaceServiceFactory() *FreeMemorySpaceService {
	return newFreeMemorySpaceService()
}

func newFreeMemorySpaceService() *FreeMemorySpaceService {
	return &FreeMemorySpaceService{}
}

type FreeMemorySpaceService struct {
}

func (service *FreeMemorySpaceService) Execute(ctx context.Context, request *contracts.FreeMemorySpaceRequest) (*dto.BooleanResultDto, error) {
	return nil, nil
}
