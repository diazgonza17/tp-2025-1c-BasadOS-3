package entity

import (
	"time"
)

// PcbInMemory represents an instance of pcb located in memory
type PcbInMemory struct {
	PID           int
	Size          int
	PageTable     *PageTable
	SwapPositions map[int]int // Page --> offset in swap -- En desuso por ahora
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Metrics       *ProcessMetrics
}

func NewPcbInMemory(pid int, size int) *PcbInMemory {
	return &PcbInMemory{
		PID:           pid,
		Size:          size,
		PageTable:     nil,
		SwapPositions: make(map[int]int),
		CreatedAt:     time.Now(),
		Metrics:       NewProcessMetrics(),
	}
}
