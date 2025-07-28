package helpers

import (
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
	if queueToSort.Len() == 1 {
		return
	}

	n := queueToSort.Len()
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			est1 := estHelper.BuildPcbEstimation(queueToSort.RetrieveByIndex(j))
			est2 := estHelper.BuildPcbEstimation(queueToSort.RetrieveByIndex(j + 1))
			if est1 > est2 {
				majorPcb := queueToSort.RetrieveByIndex(j)
				minorPcb := queueToSort.RetrieveByIndex(j + 1)

				queueToSort.Dequeue(majorPcb)
				queueToSort.Dequeue(minorPcb)

				queueToSort.InsertByIndex(minorPcb, j)
				queueToSort.InsertByIndex(majorPcb, j+1)
			}
		}
	}
}
