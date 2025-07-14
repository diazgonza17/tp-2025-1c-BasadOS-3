package repository

import (
	"context"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"
)

type BaseKernelRepository interface {
	InformDumpFinalizationStatus(context.Context, *dto.DumpFinalizationMessage) errorhandler.ApiError
}
