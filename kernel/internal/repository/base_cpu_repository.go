package repository

import (
	"context"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/controller/contracts"
)

type BaseCpuRepository interface {
	IsAvailable() bool
	DispatchProcess(ctx context.Context, dispatchRequest *contracts.DispatchProcessRequest) errorhandler.ApiError
	SentInterrupt(ctx context.Context, interruptRequest *contracts.InterruptRequest) errorhandler.ApiError
}
