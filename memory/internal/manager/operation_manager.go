package manager

import (
	"log"
	"sync"
)

type Metrics struct {
	PageTableAccesses   int
	InstructionsFetched int
	SwapWrites          int
	SwapReads           int
	MemoryReads         int
	MemoryWrites        int
}

type OperationManager struct {
	metrics map[int]*Metrics // PID -> Métricas
	mutex   sync.RWMutex
}

func NewOperationManager() *OperationManager {
	return &OperationManager{
		metrics: make(map[int]*Metrics),
	}
}

func (om *OperationManager) LogInstructionFetch(pid int, pc int, instruction string) {
	log.Printf("## PID: %d - Obtener instrucción: %d - Instrucción: %s", pid, pc, instruction)
	om.UpdateMetric(pid, "InstructionsFetched")
}

func (om *OperationManager) LogMemoryAccess(pid int, address int, size int, write bool) {
	operation := "Lectura"
	if write {
		operation = "Escritura"
		om.UpdateMetric(pid, "MemoryWrites")
	} else {
		om.UpdateMetric(pid, "MemoryReads")
	}
	log.Printf("## PID: %d - %s - Dir. Física: %d - Tamaño: %d", pid, operation, address, size)
}

func (om *OperationManager) LogMemoryDump(pid int) {
	log.Printf("## PID: %d - Memory Dump solicitado", pid)
}

func (om *OperationManager) LogProcessCreation(pid int, size int) {
	log.Printf("## PID: %d - Proceso Creado - Tamaño: %d", pid, size)
}

func (om *OperationManager) LogProcessDestruction(pid int) {
	om.mutex.RLock()
	m := om.metrics[pid]
	om.mutex.RUnlock()

	log.Printf("## PID: %d - Proceso Destruido - Métricas - Acc.T.Pag: %d; Inst.Sol.: %d; SWAP: %d; Mem.Prin.: %d; Lec.Mem.: %d; Esc.Mem.: %d",
		pid,
		m.PageTableAccesses,
		m.InstructionsFetched,
		m.SwapWrites+m.SwapReads,
		m.SwapReads, // cantidad subidas memoria principal
		m.MemoryReads,
		m.MemoryWrites,
	)
}

func (om *OperationManager) UpdateMetric(pid int, field string) {
	om.mutex.Lock()
	defer om.mutex.Unlock()

	if _, ok := om.metrics[pid]; !ok {
		om.metrics[pid] = &Metrics{}
	}

	switch field {
	case "PageTableAccesses":
		om.metrics[pid].PageTableAccesses++
	case "InstructionsFetched":
		om.metrics[pid].InstructionsFetched++
	case "SwapWrites":
		om.metrics[pid].SwapWrites++
	case "SwapReads":
		om.metrics[pid].SwapReads++
	case "MemoryReads":
		om.metrics[pid].MemoryReads++
	case "MemoryWrites":
		om.metrics[pid].MemoryWrites++
	}
}
