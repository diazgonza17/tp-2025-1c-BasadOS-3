package entity

import (
	"sync"
)

// RealMemory it represent the whole RAM memory in which will locate our processes
type RealMemory struct {
	data       []byte
	frameUsage []bool // true = usado, false = libre
	frames     []Frame
	frameSize  int
	mutex      sync.Mutex
}

type Frame struct {
	UsedBy int // PID que usa dicho frame
}
