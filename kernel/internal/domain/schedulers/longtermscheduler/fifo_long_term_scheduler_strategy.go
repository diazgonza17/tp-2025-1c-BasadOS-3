package longtermscheduler

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	repo "github.com/sisoputnfrba/tp-golang/kernel/internal/repository/memory"
	"log/slog"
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
	fifo.newProcessQueue.WaitForItems()

	nextProcess := fifo.newProcessQueue.Peek()
	if nextProcess == nil {
		slog.Debug("No se encontraron procesos en la cola NEW")
		fifo.newProcessQueue.Mu.Unlock()
		return
	}

	ctx := context.Background()
	memoryRequest := &dto.MemoryAvailabilityRequest{
		PID:                 nextProcess.PID,
		PcbSize:             nextProcess.Size,
		InstructionFilePath: nextProcess.InstructionsFileName,
	}

	memoryAvailability, err := fifo.memoryRepository.RequestAvailability(ctx, memoryRequest)
	if err != nil {
		slog.Error("Error requesting new process availability with memory app", err)
		fifo.newProcessQueue.Mu.Unlock()
		return
	}

	if !memoryAvailability.IsAvailable {
		slog.Error("PID: ", memoryRequest.PID, " not allowed by memory")
		fifo.newProcessQueue.Mu.Unlock()
		return
	}

	fifo.newProcessQueue.Dequeue(nextProcess)
	fifo.newProcessQueue.Mu.Unlock()

	nextProcess.ChangeStatus(enum.ProcessStatusReady)
	fifo.readyProcessQueue.Mu.Lock()
	fifo.readyProcessQueue.Enqueue(nextProcess)
	fifo.readyProcessQueue.Mu.Unlock()

	fifo.shortTermSchedulerNews <- dto.SchedulerNew{
		PID:          nextProcess.PID,
		ActualStatus: enum.ProcessStatusReady,
		NewStatus:    enum.ProcessStatusExec,
		Receiver:     enum.SubModuleShortTermScheduler,
	}
	fifo.readyProcessQueue.ItemReleased()
}
