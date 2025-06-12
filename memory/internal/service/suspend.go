package service

import (
	"fmt"
	"math"
	"time"
)

func (s *UserMemoryService) SuspendProcess(pid int) error {
	pageTable, ok := s.pageTableByPID[pid]
	if !ok {
		return fmt.Errorf("page table for PID %d not found", pid)
	}

	frames := []int{}
	pageCount := 1 << (s.levels * int(math.Log2(float64(s.entriesPerLevel))))
	for i := 0; i < pageCount; i++ {
		frame, err := pageTable.ResolveAddress(i, func() {
			s.opManager.UpdateMetric(pid, "PageTableAccesses")
			time.Sleep(time.Millisecond * time.Duration(s.delayMs))
		})
		if err != nil {
			continue
		}

		pageData := s.memory.ReadPage(frame)
		if err := s.swap.WriteToSwap(pid, i, pageData); err != nil {
			return err
		}
		s.opManager.UpdateMetric(pid, "SwapWrites")
		frames = append(frames, frame)
	}

	s.memory.FreeFrames(frames)
	return nil
}
