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
	// Recursively traverse the page table structure to allocate frames at the last level.
	frameIndex := 0
	allocator.allocateFrames(pcb.PageTable, &frameIndex, allocatedFrames)
}

func (allocator *FramesAllocator) allocateFrames(table *entity.PageTable, frameIndex *int, allocatedFrames []int) {
	// Verifica si es el ultimo nivel
	if table.Level == allocator.Levels-1 {
		for i := 0; i < table.EntriesPerLevel && *frameIndex < len(allocatedFrames); i++ {
			table.Entries[i] = &entity.PageTableEntry{
				Frame:   allocatedFrames[*frameIndex],
				Present: true,
			}
			*frameIndex++
		}
		return
	}

	for i := range table.Entries {
		if table.Entries[i] != nil && table.Entries[i].PageTable != nil {
			allocator.allocateFrames(table.Entries[i].PageTable, frameIndex, allocatedFrames)
		}
	}
}
