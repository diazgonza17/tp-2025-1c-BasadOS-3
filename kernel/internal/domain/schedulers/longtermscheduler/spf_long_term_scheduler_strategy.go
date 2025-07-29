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

func SpfLongTermSchedulerFactory() *SpfLongTermSchedulerStrategy {
	return newSpfLongTermSchedulerStrategy(repo.MemoryRepositoryFactory())
}

func newSpfLongTermSchedulerStrategy(memoryRepository repository.BaseMemoryRepository) *SpfLongTermSchedulerStrategy {
	return &SpfLongTermSchedulerStrategy{
		memoryRepository: memoryRepository,
	}
}

type SpfLongTermSchedulerStrategy struct {
	newProcessQueue   *queue.ProcessQueue
	readyProcessQueue *queue.ProcessQueue

	memoryRepository repository.BaseMemoryRepository
}

func (spf *SpfLongTermSchedulerStrategy) SetupStrategy(data *StrategyInitialData) {
	spf.newProcessQueue = data.NewProcessQueue
	spf.readyProcessQueue = data.ReadyProcessQueue
}

func (spf *SpfLongTermSchedulerStrategy) StartNewProcess() {
	spf.newProcessQueue.Mu.Lock()
	defer spf.newProcessQueue.Mu.Unlock()

	nextProcess := spf.newProcessQueue.RetrieveSmallerPCB()
	if nextProcess == nil {
		spf.newProcessQueue.ItemReleased()
		return
	}

	ctx := context.Background()
	memoryRequest := &dto.MemoryAvailabilityRequest{
		PID:                 nextProcess.PID,
		PcbSize:             nextProcess.Size,
		InstructionFilePath: nextProcess.InstructionsFileName,
	}

	if err := spf.memoryRepository.RequestAvailability(ctx, memoryRequest); err != nil {
		shared.Logger().ScreenLogger().Error("Error requesting new process availability with memory app", err)
		spf.newProcessQueue.ItemReleased()
		return
	}

	spf.newProcessQueue.Dequeue(nextProcess)

	nextProcess.ChangeStatus(enum.ProcessStatusReady)
	spf.readyProcessQueue.Mu.Lock()
	spf.readyProcessQueue.Enqueue(nextProcess)
	spf.readyProcessQueue.Mu.Unlock()

	spf.readyProcessQueue.ItemReleased()
}
