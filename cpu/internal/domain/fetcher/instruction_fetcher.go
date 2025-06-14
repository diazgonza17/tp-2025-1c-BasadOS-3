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

func (fetcher *InstructionFetcher) FetchNextInstruction(ctx context.Context, pid, pc int, instructionFileName string) (*dto.InstructionConfig, error) {
	return fetcher.memoryRepository.GetInstructionByPC(ctx, pid, pc, instructionFileName)
}

/*func (fetcher *InstructionFetcher) FetchAllInstructions(ctx context.Context, pid, _ int, instructionFileName string) ([]dto.InstructionConfig, error) {
	return fetcher.memoryRepository.GetAllInstructions(ctx, pid, instructionFileName)
}*/
