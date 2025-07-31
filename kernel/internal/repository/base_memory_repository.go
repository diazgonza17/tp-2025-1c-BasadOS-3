package repository

import (
	"context"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
)

type BaseMemoryRepository interface {
	PingMemory(ctx context.Context) (*httpmessages.PingMessage, errorhandler.ApiError)
	RequestAvailability(ctx context.Context, memoryAvailabilityRequest *dto.MemoryAvailabilityRequest) (*dto.MemoryAvailabilityResponse, errorhandler.ApiError)
	InformProcessTermination(ctx context.Context, request *dto.MemoryProcessTerminationRequest) (*dto.MemoryProcessTerminationResponse, errorhandler.ApiError)
	FreeMemorySpace(ctx context.Context, request *dto.FreeMemorySpaceRequest) (*dto.FreeMemorySpaceResponse, errorhandler.ApiError)
	InformProcessSuspended(ctx context.Context, request *dto.PidDto) errorhandler.ApiError
	InformProcessResumed(ctx context.Context, request *dto.PidDto) errorhandler.ApiError
	DumpOperation(ctx context.Context, request *dto.PidDto) errorhandler.ApiError
}
