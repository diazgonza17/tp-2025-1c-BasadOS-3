package service

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
	"time"

	"github.com/sisoputnfrba/tp-golang/memory/internal/domain"
	"github.com/sisoputnfrba/tp-golang/memory/internal/manager"
	"github.com/sisoputnfrba/tp-golang/memory/internal/swap"
)

type UserMemoryService struct {
	memory               *entity.RealMemory
	pageTableByPID       map[int]*domain.PageTable
	instructionsByPID    map[int][]domain.Instruction
	allocatedFramesByPID map[int][]int
	opManager            *manager.OperationManager
	swap                 *swap.SwapManager
	delayMs              int
	levels               int
	entriesPerLevel      int
}

func (s *UserMemoryService) WriteByte(pid int, virtualAddr int, value byte) error {
	pt, ok := s.pageTableByPID[pid]
	if !ok {
		return fmt.Errorf("page table for PID %d not found", pid)
	}

	frame, err := pt.ResolveAddress(virtualAddr, func() {
		s.opManager.UpdateMetric(pid, "PageTableAccesses")
		time.Sleep(time.Millisecond * time.Duration(s.delayMs))
	})
	if err != nil {
		return err
	}

	offset := virtualAddr % s.memory.PageSize()
	err = s.memory.Write(frame, offset, value)
	if err == nil {
		s.opManager.UpdateMetric(pid, "MemoryWrites")
		s.opManager.LogMemoryAccess(pid, frame*s.memory.PageSize()+offset, 1, true)
	}
	return err
}

func (s *UserMemoryService) ReadByte(pid int, virtualAddr int) (byte, error) {
	pt, ok := s.pageTableByPID[pid]
	if !ok {
		return 0, fmt.Errorf("page table for PID %d not found", pid)
	}

	frame, err := pt.ResolveAddress(virtualAddr, func() {
		s.opManager.UpdateMetric(pid, "PageTableAccesses")
		time.Sleep(time.Millisecond * time.Duration(s.delayMs))
	})
	if err != nil {
		return 0, err
	}

	offset := virtualAddr % s.memory.PageSize()
	val, err := s.memory.Read(frame, offset)
	if err == nil {
		s.opManager.UpdateMetric(pid, "MemoryReads")
		s.opManager.LogMemoryAccess(pid, frame*s.memory.PageSize()+offset, 1, false)
	}
	return val, err
}

func (s *UserMemoryService) ReadPage(pid int, virtualAddr int) ([]byte, error) {
	pt := s.pageTableByPID[pid]
	frame, err := pt.ResolveAddress(virtualAddr, func() {
		s.opManager.UpdateMetric(pid, "PageTableAccesses")
		time.Sleep(time.Millisecond * time.Duration(s.delayMs))
	})
	if err != nil {
		return nil, err
	}
	page := s.memory.ReadPage(frame)
	s.opManager.UpdateMetric(pid, "MemoryReads")
	s.opManager.LogMemoryAccess(pid, frame*s.memory.PageSize(), s.memory.PageSize(), false)
	return page, nil
}

func (s *UserMemoryService) WritePage(pid int, virtualAddr int, page []byte) error {
	pt := s.pageTableByPID[pid]
	frame, err := pt.ResolveAddress(virtualAddr, func() {
		s.opManager.UpdateMetric(pid, "PageTableAccesses")
		time.Sleep(time.Millisecond * time.Duration(s.delayMs))
	})
	if err != nil {
		return err
	}
	err = s.memory.WritePage(frame, page)
	if err == nil {
		s.opManager.UpdateMetric(pid, "MemoryWrites")
		s.opManager.LogMemoryAccess(pid, frame*s.memory.PageSize(), s.memory.PageSize(), true)
	}
	return err
}
