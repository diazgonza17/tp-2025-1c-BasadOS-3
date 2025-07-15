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
	// Si es el último nivel, se asigna frames a las paginas
	if table.Level == allocator.Levels-1 {
		// En el ultimo nivel, se asigna frames fisicos a la memoria
		for i := 0; i < table.EntriesPerLevel && *frameIndex < len(allocatedFrames); i++ {
			entry := &entity.PageTableEntry{}
			entry.Frame = allocatedFrames[*frameIndex]
			entry.Present = true
			*frameIndex++

			table.Entries[i] = entry
		}
	} else {
		// En niveles intermedios, recursivamente se asigna frames a las sub-tablas
		for i := 0; i < table.EntriesPerLevel; i++ {
			if entry, exists := table.Entries[i]; exists && entry.PageTable != nil {
				allocator.allocateFrames(entry.PageTable, frameIndex, allocatedFrames)
			}
		}
	}
}
