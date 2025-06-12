package service

func (s *UserMemoryService) TerminateProcess(pid int) error {
	// Liberar marcos físicos
	frameList, ok := s.allocatedFramesByPID[pid]
	if ok {
		s.memory.FreeFrames(frameList)
		delete(s.allocatedFramesByPID, pid)
	}

	// Eliminar tabla de páginas
	delete(s.pageTableByPID, pid)

	// Eliminar instrucciones del proceso
	delete(s.instructionsByPID, pid)

	// Limpiar swap
	s.swap.FreeSwapSpace(pid)

	// 5. Log final de métricas
	s.opManager.LogProcessDestruction(pid)

	return nil
}
