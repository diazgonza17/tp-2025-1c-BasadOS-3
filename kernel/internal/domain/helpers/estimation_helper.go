package helpers

import (
	"sort"

	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
)

func NewEstimationHelper(estAlfa float64) *EstimationHelper {
	return &EstimationHelper{
		estAlfa: estAlfa,
	}
}

type EstimationHelper struct {
	estAlfa float64
}

func (estHelper *EstimationHelper) BuildPcbEstimation(pcb *entity.PCB) float64 {
	lastEstimation := pcb.LastExecutionDetails.LastEstDuration
	lastExecution := pcb.LastExecutionDetails.LastExecDuration

	actualEstimation := (lastEstimation * (1 - estHelper.estAlfa)) + (lastExecution * estHelper.estAlfa)
	pcb.LastExecutionDetails.LastEstDuration = actualEstimation

	return actualEstimation
}

func (estHelper *EstimationHelper) SortQueue(queueToSort *queue.ProcessQueue) {
	if queueToSort.Len() <= 1 {
		return
	}

	// Extraer todos los procesos para ordenarlos eficientemente
	processes := make([]*entity.PCB, 0, queueToSort.Len())
	for queueToSort.Len() > 0 {
		process := queueToSort.Peek()
		if process == nil {
			break
		}
		queueToSort.Dequeue(process)
		processes = append(processes, process)
	}

	// Ordenar usando sort.Slice (implementación de introsort - O(n log n))
	sort.Slice(processes, func(i, j int) bool {
		est1 := estHelper.BuildPcbEstimation(processes[i])
		est2 := estHelper.BuildPcbEstimation(processes[j])
		return est1 < est2
	})

	// Re-encolar los procesos ordenados
	for _, process := range processes {
		queueToSort.Enqueue(process)
	}
}
