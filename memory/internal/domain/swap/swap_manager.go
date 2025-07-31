package swap

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type SwapManager struct {
	file     *os.File
	pageSize int
	delayMs  int
	mutex    sync.Mutex
	offsets  map[int]map[int]int64 // PID -> Página -> Offset
}

func NewSwapManager(swapPath string, pageSize int, delayMs int) (*SwapManager, error) {
	file, err := os.OpenFile(filepath.Clean(swapPath), os.O_CREATE|os.O_RDWR, 0666)
	if err != nil {
		return nil, err
	}

	return &SwapManager{
		file:     file,
		pageSize: pageSize,
		delayMs:  delayMs,
		offsets:  make(map[int]map[int]int64),
	}, nil
}

func (s *SwapManager) WriteToSwap(pid int, page int, data []byte) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if len(data) != s.pageSize {
		return fmt.Errorf("invalid page size")
	}

	offset := s.getOrCreateOffset(pid, page)
	_, err := s.file.WriteAt(data, offset)
	time.Sleep(time.Millisecond * time.Duration(s.delayMs))
	return err
}

func (s *SwapManager) ReadFromSwap(pid int, page int) ([]byte, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	offset := s.getOffset(pid, page)
	data := make([]byte, s.pageSize)
	_, err := s.file.ReadAt(data, offset)
	time.Sleep(time.Millisecond * time.Duration(s.delayMs))
	return data, err
}

func (s *SwapManager) FreeSwapSpace(pid int) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.offsets, pid)
}

func (s *SwapManager) getOrCreateOffset(pid int, page int) int64 {
	if _, ok := s.offsets[pid]; !ok {
		s.offsets[pid] = make(map[int]int64)
	}
	if offset, ok := s.offsets[pid][page]; ok {
		return offset
	}

	info, err := s.file.Stat()
	if err != nil {
		panic("Error reading swap file stat: " + err.Error())
	}
	offset := info.Size()

	s.offsets[pid][page] = offset
	return offset
}

func (s *SwapManager) getOffset(pid int, page int) int64 {
	if pages, ok := s.offsets[pid]; ok {
		return pages[page]
	}
	return 0
}
