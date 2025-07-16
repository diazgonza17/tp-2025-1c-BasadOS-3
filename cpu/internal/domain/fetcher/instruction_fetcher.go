package fetcher

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"

	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
)

type InstructionFetcher struct {
	memoryRepository *repository.MemoryRepository
}

func NewInstructionFetcher(memoryRepo *repository.MemoryRepository) *InstructionFetcher {
	return &InstructionFetcher{
		memoryRepository: memoryRepo,
	}
}

func (fetcher *InstructionFetcher) FetchNextInstruction(ctx context.Context, basicExecData *dto.ExecutionBasicData, instructionFileName string) (*dto.InstructionConfig, error) {
	shared.Logger().Info(fmt.Sprintf("## PID: %d - FETCH - Program Counter: %d", basicExecData.PID, basicExecData.PC))
	return fetcher.memoryRepository.GetInstructionByPC(ctx, basicExecData.PID, basicExecData.PC, instructionFileName)
}
