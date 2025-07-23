package repository

import (
	"context"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
)

type BaseIoRepository interface {
	IsAvailable() bool
	Use()
	Release()
	GetIp() string
	RequestIoOperation(ctx context.Context, PID, time int) errorhandler.ApiError
}
