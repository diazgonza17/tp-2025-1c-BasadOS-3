package fetcher

import (
	"context"

	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
)

type InstructionFetcher struct {
	kernelRepository *repository.KernelRepository
}

func NewInstructionFetcher(kernelRepo *repository.KernelRepository) *InstructionFetcher {
	return &InstructionFetcher{kernelRepository: kernelRepo}
}

func (f *InstructionFetcher) FetchInstruction(ctx context.Context, pid int) (*dto.InstructionConfig, error) {
	return f.kernelRepository.GetNextInstruction(ctx, pid)
}
