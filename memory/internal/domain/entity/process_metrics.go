package entity

import (
	"sync"
	"time"
)

type ProcessMetrics struct {
	pageTableAccesses   int
	instructionsFetched int
	swapOuts            int
	swapIns             int
	memoryReads         int
	memoryWrites        int
	lastUpdated         time.Time
	mutex               sync.Mutex
}

func NewProcessMetrics() *ProcessMetrics {
	return &ProcessMetrics{
		lastUpdated: time.Now(),
	}
}

func (m *ProcessMetrics) IncrementPageTableAccesses() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.pageTableAccesses++
	m.lastUpdated = time.Now()
}

func (m *ProcessMetrics) PageTableAccesses() int {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.pageTableAccesses
}

func (m *ProcessMetrics) IncrementInstructionsFetched() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.instructionsFetched++
	m.lastUpdated = time.Now()
}

func (m *ProcessMetrics) InstructionsFetched() int {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.instructionsFetched
}

func (m *ProcessMetrics) SwapOuts() int {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.swapOuts
}

func (m *ProcessMetrics) SwapIns() int {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.swapIns
}

func (m *ProcessMetrics) IncrementMemoryReads() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.memoryReads++
	m.lastUpdated = time.Now()
}

func (m *ProcessMetrics) MemoryReads() int {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.memoryReads
}

func (m *ProcessMetrics) IncrementMemoryWrites() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.memoryWrites++
	m.lastUpdated = time.Now()
}

func (m *ProcessMetrics) MemoryWrites() int {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.memoryWrites
}

func (m *ProcessMetrics) LastUpdated() time.Time {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.lastUpdated
}

func (m *ProcessMetrics) IncrementSwapOutsBy(count int) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.swapOuts += count
	m.lastUpdated = time.Now()
}

func (m *ProcessMetrics) IncrementSwapInsBy(count int) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.swapIns += count
	m.lastUpdated = time.Now()
}
