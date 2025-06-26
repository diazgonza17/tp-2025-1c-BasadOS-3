package entity

import (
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
		data:       data,
		frames:     frames,
		frameUsage: frameUsage,
		frameSize:  frameSize,
		mutex:      mutex,
	}
}

// RealMemory it represent the whole RAM memory in which will locate our processes
type RealMemory struct {
	data       []byte
	frameSize  int
	frames     []*Frame
	frameUsage []bool // true = usado, false = libre
	mutex      *sync.Mutex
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
