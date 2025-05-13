package repository

import (
	"context"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
)

type BaseCpuRepository interface {
	DispatchProcess(ctx context.Context, dispatchRequest *dto.DispatchProcessRequest) errorhandler.ApiError
	SentInterrupt(ctx context.Context, interruptRequest *contracts.InterruptRequest) errorhandler.ApiError
}
