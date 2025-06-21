package fetcher

import (
	"context"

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
	return fetcher.memoryRepository.GetInstructionByPC(ctx, basicExecData.PID, basicExecData.PC, instructionFileName)
}
