package repository

import (
	"context"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
)

type BaseCpuRepository interface {
	GetID() string
	DispatchProcess(ctx context.Context, dispatchRequest *dto.DispatchProcessRequest) errorhandler.ApiError
	SentInterrupt(ctx context.Context, interruptRequest *dto.InterruptRequest) errorhandler.ApiError
}
