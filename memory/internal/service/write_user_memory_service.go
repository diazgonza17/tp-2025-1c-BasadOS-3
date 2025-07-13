package service

import (
	"context"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
)

func WriteMemoryUserServiceFactory() *WriteMemoryUserService {
	return newWriteMemoryUserService()
}

func newWriteMemoryUserService() *WriteMemoryUserService {
	return &WriteMemoryUserService{}
}

type WriteMemoryUserService struct{}

func (service *WriteMemoryUserService) Execute(ctx context.Context, pid int, frameNumber int, offset int, content string) (bool, errorhandler.ApiError) {
	return true, nil
}
