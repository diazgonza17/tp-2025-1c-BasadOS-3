package service

import "fmt"

func (s *UserMemoryService) UnsuspendProcess(pid int, requiredPages int) error {
	pageTable, ok := s.pageTableByPID[pid]
	if !ok {
		return fmt.Errorf("page table for PID %d not found", pid)
	}

	frames, err := s.memory.AllocateFrames(requiredPages)
	if err != nil {
		return err
	}

	for i, frame := range frames {
		pageData, err := s.swap.ReadFromSwap(pid, i)
		if err != nil {
			return err
		}
		err = s.memory.WritePage(frame, pageData)
		if err != nil {
			return err
		}
		s.opManager.UpdateMetric(pid, "SwapReads")
		pageTable.Map(i, frame)
	}

	// Limpiar SWAP
	s.swap.FreeSwapSpace(pid)
	return nil
}
