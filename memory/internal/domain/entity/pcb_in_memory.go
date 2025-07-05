package entity

import (
	"time"
)

// PcbInMemory represents an instance of pcb located in memory
type PcbInMemory struct {
	PID             int
	Size            int
	PageTable       *PageTable
	Instructions    []string
	AllocatedFrames []int       // Frames asignados a este proceso
	SwapPositions   map[int]int // Page --> offset in swap -- En desuso por ahora
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func NewPcbInMemory(pid int, size int, levels int, entriesPerLevel int) *PcbInMemory {
	return &PcbInMemory{
		PID:             pid,
		Size:            size,
		PageTable:       NewPageTable(levels, entriesPerLevel),
		Instructions:    make([]string, 0),
		SwapPositions:   make(map[int]int),
		AllocatedFrames: make([]int, 0),
		CreatedAt:       time.Now(),
	}
}

// SetInstructions asigna las instrucciones al proceso
func (p *PcbInMemory) SetInstructions(instructions []string) {
	p.Instructions = instructions
}

// SetAllocatedFrames asigna los frames reservados al proceso
func (p *PcbInMemory) SetAllocatedFrames(frames []int) {
	p.AllocatedFrames = frames
}

// GetFrameCount obtiene el número de frames asignados
func (p *PcbInMemory) GetFrameCount() int {
	return len(p.AllocatedFrames)
}

// IsFrameAllocated verifica si un frame está asignado a este proceso
func (p *PcbInMemory) IsFrameAllocated(frameIndex int) bool {
	for _, frame := range p.AllocatedFrames {
		if frame == frameIndex {
			return true
		}
	}
	return false
}
