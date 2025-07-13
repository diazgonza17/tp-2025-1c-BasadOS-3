package service

import (
	"context"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
)

func ReadMemoryUserServiceFactory() *ReadMemoryUserService {
	return newReadMemoryUserService()
}

func newReadMemoryUserService() *ReadMemoryUserService {
	return &ReadMemoryUserService{}
}

type ReadMemoryUserService struct{}

func (service *ReadMemoryUserService) Execute(ctx context.Context, pid, frameNumber, offset int) errorhandler.ApiError {
	return nil
}
