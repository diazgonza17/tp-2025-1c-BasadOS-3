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

func (fetcher *InstructionFetcher) FetchInstruction(ctx context.Context, pid, pc int) (*dto.InstructionConfig, error) {
	return fetcher.memoryRepository.GetNextInstruction(ctx, pid, pc)
}
