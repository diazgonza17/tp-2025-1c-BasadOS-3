package longtermscheduler

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	repo "github.com/sisoputnfrba/tp-golang/kernel/internal/repository/memory"
)

func FifoLongTermSchedulerStrategyFactory() *FifoLongTermSchedulerStrategy {
	return newFifoLongTermSchedulerStrategy(repo.MemoryRepositoryFactory())
}

func newFifoLongTermSchedulerStrategy(memoryRepository repository.BaseMemoryRepository) *FifoLongTermSchedulerStrategy {
	return &FifoLongTermSchedulerStrategy{
		memoryRepository: memoryRepository,
	}
}

type FifoLongTermSchedulerStrategy struct {
	newProcessQueue   *queue.ProcessQueue
	readyProcessQueue *queue.ProcessQueue

	memoryRepository       repository.BaseMemoryRepository
	newsChannel            chan dto.SchedulerNew
	shortTermSchedulerNews chan dto.SchedulerNew
}

func (fifo *FifoLongTermSchedulerStrategy) SetupStrategy(data *StrategyInitialData) {
	fifo.newsChannel = data.NewsChannel
	fifo.newProcessQueue = data.NewProcessQueue
	fifo.readyProcessQueue = data.ReadyProcessQueue
	fifo.shortTermSchedulerNews = data.ShortTermSchedulerNews
}

func (fifo *FifoLongTermSchedulerStrategy) StartNewProcess() {
	fifo.newProcessQueue.Mu.Lock()
	defer fifo.newProcessQueue.Mu.Unlock()

	nextProcess := fifo.newProcessQueue.Peek()
	if nextProcess == nil {
		return
	}

	ctx := context.Background()
	memoryRequest := &dto.MemoryAvailabilityRequest{
		PID:                 nextProcess.PID,
		PcbSize:             nextProcess.Size,
		InstructionFilePath: nextProcess.InstructionsFileName,
	}

	if err := fifo.memoryRepository.RequestAvailability(ctx, memoryRequest); err != nil {
		shared.Logger().ScreenLogger().Debug("error requesting new process availability with memory app", err)
		// TODO: Agregar reencolado de la tarea (hay que agregar la task queue a la estrategia)
		return
	}

	fifo.newProcessQueue.Dequeue(nextProcess)

	nextProcess.ChangeStatus(enum.ProcessStatusReady)
	fifo.readyProcessQueue.Mu.Lock()
	fifo.readyProcessQueue.Enqueue(nextProcess)
	fifo.readyProcessQueue.Mu.Unlock()

	fifo.readyProcessQueue.ItemReleased()
}
