package service

import (
	"context"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
)

func DumpMemoryServiceFactory() *DumpMemoryService {
	return newDumpMemoryService()
}

func newDumpMemoryService() *DumpMemoryService {
	return &DumpMemoryService{}
}

type DumpMemoryService struct{}

func (service *DumpMemoryService) Execute(ctx context.Context, pid int) errorhandler.ApiError {
	return nil // TODO: Implementar
}
