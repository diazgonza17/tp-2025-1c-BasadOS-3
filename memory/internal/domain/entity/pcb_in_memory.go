package entity

// PcbInMemory represents an instance of pcb located in memory
type PcbInMemory struct {
	PID           int
	Size          int
	PageTable     PageTable
	Instructions  []string
	SwapPositions map[int]int // Page --> offset in swap
	// TODO: Agregar las metricas
}

func NewPcbInMemory() *PcbInMemory {
	return &PcbInMemory{}
}

func (p *PcbInMemory) loadInstructions() error {
	return nil
}
