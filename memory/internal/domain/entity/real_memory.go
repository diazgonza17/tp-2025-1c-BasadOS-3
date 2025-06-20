package entity

import (
	"errors"
	"sync"
)

type RealMemory struct {
	data        []byte
	pageSize    int
	totalFrames int
	frameUsage  []bool // true = usado, false = libre
	mutex       sync.Mutex
}

func NewMemory(memorySize int, pageSize int) *RealMemory {
	totalFrames := memorySize / pageSize
	return &RealMemory{
		data:        make([]byte, memorySize),
		pageSize:    pageSize,
		totalFrames: totalFrames,
		frameUsage:  make([]bool, totalFrames),
	}
}

func (m *RealMemory) AllocateFrames(count int) ([]int, error) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	allocated := []int{}
	for i := 0; i < m.totalFrames && len(allocated) < count; i++ {
		if !m.frameUsage[i] {
			m.frameUsage[i] = true
			allocated = append(allocated, i)
		}
	}

	if len(allocated) < count {
		// rollback
		for _, f := range allocated {
			m.frameUsage[f] = false
		}
		return nil, errors.New("not enough free frames")
	}

	return allocated, nil
}

func (m *RealMemory) FreeFrames(frames []int) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	for _, f := range frames {
		m.frameUsage[f] = false
	}
}

func (m *RealMemory) Write(frame int, offset int, value byte) error {
	if offset >= m.pageSize || frame >= m.totalFrames {
		return errors.New("out of bounds")
	}
	m.data[frame*m.pageSize+offset] = value
	return nil
}

func (m *RealMemory) Read(frame int, offset int) (byte, error) {
	if offset >= m.pageSize || frame >= m.totalFrames {
		return 0, errors.New("out of bounds")
	}
	return m.data[frame*m.pageSize+offset], nil
}

func (m *RealMemory) WritePage(frame int, page []byte) error {
	if len(page) != m.pageSize {
		return errors.New("invalid page size")
	}
	copy(m.data[frame*m.pageSize:], page)
	return nil
}

func (m *RealMemory) ReadPage(frame int) []byte {
	start := frame * m.pageSize
	end := start + m.pageSize
	return m.data[start:end]
}

func (m *RealMemory) PageSize() int {
	return m.pageSize
}
