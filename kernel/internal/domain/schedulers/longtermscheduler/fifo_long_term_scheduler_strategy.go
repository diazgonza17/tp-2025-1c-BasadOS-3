package longtermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	repo "github.com/sisoputnfrba/tp-golang/kernel/internal/repository/memory"
)

func FifoLongTermSchedulerStrategyFactory() *FifoLongTermSchedulerStrategy {
	return newFifoLongTermSchedulerStrategy(
		repo.MemoryRepositoryFactory(),
	)
}

func newFifoLongTermSchedulerStrategy(memoryRepository repository.BaseMemoryRepository) *FifoLongTermSchedulerStrategy {
	return &FifoLongTermSchedulerStrategy{
		memoryRepository: memoryRepository,
	}
}

type FifoLongTermSchedulerStrategy struct {
	memoryRepository repository.BaseMemoryRepository
}

func (fifo *FifoLongTermSchedulerStrategy) PerformScheduleOperation(
	newProcessQueue,
	readyProcessQueue,
	exitProcessQueue,
	susReadyQueue *queue.Queue[*entity.PCB],
) {
}

func (fifo *FifoLongTermSchedulerStrategy) PlanifyQueue(newProcessQueue *queue.Queue[*entity.PCB]) {

}
