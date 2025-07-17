package middletermscheduler

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	repo "github.com/sisoputnfrba/tp-golang/kernel/internal/repository/memory"
	"strconv"
	"time"
)

func DefaultMiddleTermSchedulerStrategyFactory(newsChannel chan dto.SchedulerNew) *DefaultMiddleTermSchedulerStrategy {
	return newDefaultMiddleTermSchedulerStrategy(
		repo.MemoryRepositoryFactory(),
		newsChannel,
	)
}

func newDefaultMiddleTermSchedulerStrategy(memoryRepository repository.BaseMemoryRepository, newChannel chan dto.SchedulerNew) *DefaultMiddleTermSchedulerStrategy {
	return &DefaultMiddleTermSchedulerStrategy{
		memoryRepository: memoryRepository,
		newChannel:       newChannel,
	}
}

type DefaultMiddleTermSchedulerStrategy struct {
	memoryRepository       repository.BaseMemoryRepository
	newChannel             chan dto.SchedulerNew
	blockedProcessQueue    *queue.ProcessQueue
	susBlockedProcessQueue *queue.ProcessQueue
	susReadyProcessQueue   *queue.ProcessQueue
	longTermSchedulerNews  chan dto.SchedulerNew
}

func (strategy *DefaultMiddleTermSchedulerStrategy) SetupStrategy(
	blockedProcessQueue *queue.ProcessQueue,
	susBlockedProcessQueue *queue.ProcessQueue,
	susReadyProcessQueue *queue.ProcessQueue,
	longTermScheduler chan dto.SchedulerNew,
) {
	strategy.susReadyProcessQueue = susReadyProcessQueue
	strategy.susBlockedProcessQueue = susBlockedProcessQueue
	strategy.blockedProcessQueue = blockedProcessQueue
	strategy.longTermSchedulerNews = longTermScheduler
}

func (strategy *DefaultMiddleTermSchedulerStrategy) ChangeToSuspendBlockProcess(PID int) {
	shared.Logger().Info("Suspending process", "PID", PID)

	pcb := strategy.blockedProcessQueue.FindByPID(PID)
	if pcb == nil {
		// TODO: loggear que no encontre el pcb
		return
	}

	if pcb.Status != enum.ProcessStatusBlocked || pcb.UpdatedAt == nil {
		return
	}

	shared.Logger().ScreenLogger().Debug("Suspending process due to prolonged time in BLOCKED",
		"PID: "+strconv.Itoa(pcb.PID),
		"blocked_duration: "+time.Since(*pcb.UpdatedAt).String(),
	)

	strategy.blockedProcessQueue.Dequeue(pcb)
	pcb.ChangeStatus(enum.ProcessStatusSuspendedBlocked)
	strategy.susBlockedProcessQueue.Enqueue(pcb)

	ctx := context.Background()
	req := &dto.FreeMemorySpaceRequest{
		PID: pcb.PID,
	}

	if _, err := strategy.memoryRepository.FreeMemorySpace(ctx, req); err != nil {
		shared.Logger().Error("Failed to free memory for process",
			"PID", pcb.PID,
			"error", err,
		)
	}
	go func() {
		// TODO: Agregar pegada a cpu para borrar chaches
	}()
}

func (strategy *DefaultMiddleTermSchedulerStrategy) ChangeToSuspendReadyProcess(PID int) {
	pcb := strategy.susBlockedProcessQueue.FindByPID(PID)
	if pcb == nil {
		return
	}

	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Suspending ready process due to IO finished PID: %d", pcb.PID))

	strategy.susBlockedProcessQueue.Mu.Lock()
	strategy.susBlockedProcessQueue.Dequeue(pcb)
	strategy.susBlockedProcessQueue.Mu.Unlock()

	pcb.ChangeStatus(enum.ProcessStatusSuspendedReady)
	strategy.susReadyProcessQueue.Mu.Lock()
	strategy.susReadyProcessQueue.Enqueue(pcb)
	strategy.susReadyProcessQueue.Mu.Unlock()
	strategy.susReadyProcessQueue.ItemReleased()

	longTermNew := dto.SchedulerNew{
		PID:          PID,
		ActualStatus: pcb.Status,
		NewStatus:    enum.ProcessStatusReady,
		Receiver:     enum.SubModuleLongTermScheduler,
	}

	go func() { strategy.longTermSchedulerNews <- longTermNew }()
}
