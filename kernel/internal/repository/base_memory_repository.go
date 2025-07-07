package repository

import (
	"context"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
)

type BaseMemoryRepository interface {
	PingMemory(ctx context.Context) (*httpmessages.PingMessage, errorhandler.ApiError)
	RequestAvailability(ctx context.Context, memoryAvailabilityRequest *dto.MemoryAvailabilityRequest) errorhandler.ApiError
	InformProcessTermination(_ context.Context, _ *dto.MemoryProcessTerminationRequest) (*dto.MemoryProcessTerminationResponse, errorhandler.ApiError)
	FreeMemorySpace(ctx context.Context, _ *dto.FreeMemorySpaceRequest) (*dto.FreeMemorySpaceResponse, errorhandler.ApiError)
	InformProcessSuspended(ctx context.Context, request *dto.SuspendedProcessNotification) errorhandler.ApiError
}
