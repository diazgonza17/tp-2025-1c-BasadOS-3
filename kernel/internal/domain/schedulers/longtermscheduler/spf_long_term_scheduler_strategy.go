package longtermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	repo "github.com/sisoputnfrba/tp-golang/kernel/internal/repository/memory"
)

func SpfLongTermSchedulerFactory(newsChannel chan dto.SchedulerNew) *SpfLongTermSchedulerStrategy {
	return newSpfLongTermSchedulerStrategy(newsChannel, repo.MemoryRepositoryFactory())
}

func newSpfLongTermSchedulerStrategy(newsChannel chan dto.SchedulerNew, memoryRepository repository.BaseMemoryRepository) *SpfLongTermSchedulerStrategy {
	return &SpfLongTermSchedulerStrategy{
		memoryRepository: memoryRepository,
		newsChannel:      newsChannel,
	}
}

type SpfLongTermSchedulerStrategy struct {
	newProcessQueue      *queue.ProcessQueue
	readyProcessQueue    *queue.ProcessQueue
	execProcessQueue     *queue.ProcessQueue
	susReadyProcessQueue *queue.ProcessQueue
	exitProcessQueue     *queue.ProcessQueue

	memoryRepository       repository.BaseMemoryRepository
	newsChannel            chan dto.SchedulerNew
	shortTermSchedulerNews chan dto.SchedulerNew
}

func (spf *SpfLongTermSchedulerStrategy) SetupStrategy(
	newProcessQueue,
	readyProcessQueue,
	execProcessQueue,
	susReadyProcessQueue,
	exitProcessQueue *queue.ProcessQueue,
	shortTermSchedulerNews chan dto.SchedulerNew,
) {
}

func (spf *SpfLongTermSchedulerStrategy) PerformScheduleOperation() {}
func (spf *SpfLongTermSchedulerStrategy) FinalizeProcess(_ int)     {}
