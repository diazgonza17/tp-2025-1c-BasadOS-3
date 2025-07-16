package controller

import (
	"context"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"
)

type BaseReserveMemorySpaceService interface {
	Execute(ctx context.Context, request *dto.ReserveMemorySpaceRequest) errorhandler.ApiError
}

type BaseGetMemorySpaceService interface {
	Execute(ctx context.Context) (*contracts.MemoryAvailableSpaceResponse, error)
}

type BaseGetInstructionsService interface {
	GetInstructions(ctx context.Context, request *contracts.PIDRequest) (*contracts.InstructionsResponse, error)
	GetInstructionByLine(ctx context.Context, req *contracts.PIDLineRequest) (*contracts.InstructionResponse, errorhandler.ApiError)
}

type BaseFreeMemorySpaceService interface {
	Execute(ctx context.Context, request *contracts.FreeMemorySpaceRequest) (*dto.BooleanResultDto, error)
}

type BaseGetPageTableService interface {
	Execute(ctx context.Context, pid int) (*dto.PageTableDto, errorhandler.ApiError)
}

type BaseSuspendProcessService interface {
	Execute(ctx context.Context, pid int) errorhandler.ApiError
}

type BaseResumeProcessService interface {
	Execute(ctx context.Context, pid int) (bool, errorhandler.ApiError)
}

type BaseWriteUserMemoryService interface {
	Execute(ctx context.Context, pid, frameNumber, offset int, content string) (bool, errorhandler.ApiError)
}

type BaseReadUserMemoryService interface {
	Execute(ctx context.Context, pid, frameNumber, offset, size int) (string, errorhandler.ApiError)
}

type BaseDumpMemoryService interface {
	Execute(ctx context.Context, pid int) errorhandler.ApiError
}

type BaseGetFrameService interface {
	Execute(ctx context.Context, request *dto.GetFrameDto) (*dto.FrameDto, errorhandler.ApiError)
}
