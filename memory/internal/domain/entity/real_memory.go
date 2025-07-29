package entity

import (
	"fmt"
	"sync"
)

func NewRealMemory(memorySize, frameSize int) *RealMemory {
	data := make([]byte, memorySize)

	framesCount := memorySize / frameSize
	frameUsage := make([]bool, framesCount)
	frames := make([]*Frame, framesCount)
	for i := range frames {
		frames[i] = &Frame{}
	}

	mutex := &sync.Mutex{}
	return &RealMemory{
		data:        data,
		frames:      frames,
		frameUsage:  frameUsage,
		frameSize:   frameSize,
		mutex:       mutex,
		pcbRegistry: make(map[int]*PcbInMemory),
	}
}

// RealMemory it represent the whole RAM memory in which will locate our processes
type RealMemory struct {
	data        []byte
	frameSize   int
	frames      []*Frame
	frameUsage  []bool // true = usado, false = libre
	mutex       *sync.Mutex
	pcbRegistry map[int]*PcbInMemory // PID -> PCB
}

type Frame struct {
	UsedBy int // PID que usa dicho frame
}

func (realMemory *RealMemory) GetAvailableSpace() int {
	freeFramesCount := 0
	for i := range realMemory.frameUsage {
		if !realMemory.frameUsage[i] {
			freeFramesCount++
		}
	}

	return freeFramesCount * realMemory.frameSize
}

// ReserveFrames reserva un número específico de frames para un proceso
func (realMemory *RealMemory) ReserveFrames(pid int, framesNeeded int) ([]int, error) {
	realMemory.mutex.Lock()
	defer realMemory.mutex.Unlock()

	// Verificar que hay suficientes frames disponibles
	availableFrames := realMemory.getAvailableFrameIndices()
	if len(availableFrames) < framesNeeded {
		return nil, fmt.Errorf("not enough free frames: need %d, available %d", framesNeeded, len(availableFrames))
	}

	// Reservar los frames necesarios
	reservedFrames := availableFrames[:framesNeeded]
	for _, frameIndex := range reservedFrames {
		realMemory.frameUsage[frameIndex] = true
		realMemory.frames[frameIndex].UsedBy = pid
	}

	return reservedFrames, nil
}

// FreeFrames libera los frames usados por un proceso
func (realMemory *RealMemory) FreeFrames(pid int) {
	realMemory.mutex.Lock()
	defer realMemory.mutex.Unlock()

	for i, frame := range realMemory.frames {
		if frame.UsedBy == pid {
			realMemory.frameUsage[i] = false
			frame.UsedBy = 0
		}
	}
}

// RegisterPCB registra un PCB en memoria
func (realMemory *RealMemory) RegisterPCB(pcb *PcbInMemory) {
	realMemory.mutex.Lock()
	defer realMemory.mutex.Unlock()
	realMemory.pcbRegistry[pcb.PID] = pcb
}

// UnregisterPCB des-registra un PCB de memoria
func (realMemory *RealMemory) UnregisterPCB(pid int) {
	realMemory.mutex.Lock()
	defer realMemory.mutex.Unlock()
	delete(realMemory.pcbRegistry, pid)
}

// GetPCB obtiene un PCB por PID
func (realMemory *RealMemory) GetPCB(pid int) (*PcbInMemory, bool) {
	realMemory.mutex.Lock()
	defer realMemory.mutex.Unlock()
	pcb, exists := realMemory.pcbRegistry[pid]
	return pcb, exists
}

// getAvailableFrameIndices obtiene los índices de frames disponibles
func (realMemory *RealMemory) getAvailableFrameIndices() []int {
	var available []int
	for i, used := range realMemory.frameUsage {
		if !used {
			available = append(available, i)
		}
	}
	return available
}

// GetFrameData obtiene los datos de un frame específico
func (realMemory *RealMemory) GetFrameData(frameIndex int) ([]byte, error) {
	realMemory.mutex.Lock()
	defer realMemory.mutex.Unlock()

	if frameIndex < 0 || frameIndex >= len(realMemory.frames) {
		return nil, fmt.Errorf("invalid frame index: %d", frameIndex)
	}

	start := frameIndex * realMemory.frameSize
	end := start + realMemory.frameSize
	return realMemory.data[start:end], nil
}

// WriteFrameData escribe datos en un frame específico
func (realMemory *RealMemory) WriteFrameData(frameIndex int, data []byte) error {
	realMemory.mutex.Lock()
	defer realMemory.mutex.Unlock()

	if frameIndex < 0 || frameIndex >= len(realMemory.frames) {
		return fmt.Errorf("invalid frame index: %d", frameIndex)
	}

	if len(data) > realMemory.frameSize {
		return fmt.Errorf("data size exceeds frame size: %d > %d", len(data), realMemory.frameSize)
	}

	start := frameIndex * realMemory.frameSize
	copy(realMemory.data[start:], data)
	return nil
}

func (realMemory *RealMemory) GetPIDs() []int {
	realMemory.mutex.Lock()
	defer realMemory.mutex.Unlock()

	pids := make([]int, len(realMemory.frames))
	for i := range realMemory.pcbRegistry {
		pids[i] = realMemory.pcbRegistry[i].PID
	}
	return pids
}
