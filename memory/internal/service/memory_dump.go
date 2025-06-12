package service

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"
)

func (s *UserMemoryService) DumpProcessMemory(pid int, dumpPath string) error {
	pageTable, ok := s.pageTableByPID[pid]
	if !ok {
		return fmt.Errorf("no page table found for PID %d", pid)
	}

	timestamp := time.Now().Format("20060102-150405")
	filename := fmt.Sprintf("%d-%s.dmp", pid, timestamp)
	fullPath := filepath.Join(dumpPath, filename)

	file, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("failed to create dump file: %w", err)
	}
	defer file.Close()

	// Se sabe cuántas páginas puede tener el proceso?:
	pageCount := 1 << (s.levels * int(math.Log2(float64(s.entriesPerLevel))))

	for i := 0; i < pageCount; i++ {
		frame, err := pageTable.ResolveAddress(i, func() {
			s.opManager.UpdateMetric(pid, "PageTableAccesses")
			time.Sleep(time.Millisecond * time.Duration(s.delayMs))
		})
		if err != nil {
			continue // No mapeada
		}
		page := s.memory.ReadPage(frame)
		_, err = file.Write(page)
		if err != nil {
			return fmt.Errorf("failed to write page: %w", err)
		}
	}

	s.opManager.LogMemoryDump(pid)
	return nil
}
