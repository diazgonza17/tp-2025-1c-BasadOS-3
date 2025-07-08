package allocators

import "github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"

func NewFramesAllocator(levels int) *FramesAllocator {
	return &FramesAllocator{
		Levels: levels,
	}
}

type FramesAllocator struct {
	Levels int
}

func (allocator *FramesAllocator) Allocate(pcb *entity.PcbInMemory, allocatedFrames []int) {
	// Aloca frames recursivamente desde los niveles mas bajos hacia los superiores.
	frameIndex := 0
	allocator.allocateFrames(pcb.PageTable, &frameIndex, allocatedFrames)
}

func (allocator *FramesAllocator) allocateFrames(table *entity.PageTable, frameIndex *int, allocatedFrames []int) {
	// TODO: Implementar
}
