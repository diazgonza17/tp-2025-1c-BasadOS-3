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
	newProcessQueue   *queue.ProcessQueue
	readyProcessQueue *queue.ProcessQueue

	memoryRepository       repository.BaseMemoryRepository
	newsChannel            chan dto.SchedulerNew
	shortTermSchedulerNews chan dto.SchedulerNew
}

func (spf *SpfLongTermSchedulerStrategy) SetupStrategy(strategyInitialData *StrategyInitialData) {
	spf.newProcessQueue = strategyInitialData.NewProcessQueue
	spf.readyProcessQueue = strategyInitialData.ReadyProcessQueue
	spf.shortTermSchedulerNews = strategyInitialData.ShortTermSchedulerNews
}

func (spf *SpfLongTermSchedulerStrategy) StartNewProcess() {
	spf.newProcessQueue.WaitForItems()

	nextProcess := spf.newProcessQueue.RetrieveSmallerPCB()
	if nextProcess == nil {
		spf.newProcessQueue.Mu.Unlock()
		return
	}

	ctx := context.Background()
	memoryRequest := &dto.MemoryAvailabilityRequest{
		PID:                 nextProcess.PID,
		PcbSize:             nextProcess.Size,
		InstructionFilePath: nextProcess.InstructionsFileName,
	}

	memoryAvailability, err := spf.memoryRepository.RequestAvailability(ctx, memoryRequest)
	if err != nil {
		slog.Error("Error requesting new process availability with memory app", err)
		spf.newProcessQueue.Mu.Unlock()
		return
	}

	if !memoryAvailability.IsAvailable {
		slog.Error("PID: ", memoryRequest.PID, " not allowed by memory")
		spf.newProcessQueue.Mu.Unlock()
		return
	}

	spf.newProcessQueue.Dequeue(nextProcess)
	spf.newProcessQueue.Mu.Unlock()

	nextProcess.ChangeStatus(enum.ProcessStatusReady)
	spf.readyProcessQueue.Mu.Lock()
	spf.readyProcessQueue.Enqueue(nextProcess)
	spf.readyProcessQueue.Mu.Unlock()

	spf.shortTermSchedulerNews <- dto.SchedulerNew{
		PID:          nextProcess.PID,
		ActualStatus: enum.ProcessStatusReady,
		NewStatus:    enum.ProcessStatusExec,
		Receiver:     enum.SubModuleShortTermScheduler,
	}
	spf.readyProcessQueue.ItemReleased()
}
