package middletermscheduler

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/servicelocator"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	repo "github.com/sisoputnfrba/tp-golang/kernel/internal/repository/memory"
	"strconv"
	"time"
)

func DefaultMiddleTermSchedulerStrategyFactory(taskQueue *queue.SchedulerTaskQueue) *DefaultMiddleTermSchedulerStrategy {
	return newDefaultMiddleTermSchedulerStrategy(
		repo.MemoryRepositoryFactory(),
		taskQueue,
	)
}

func newDefaultMiddleTermSchedulerStrategy(memoryRepository repository.BaseMemoryRepository, middleTermTaskQueue *queue.SchedulerTaskQueue) *DefaultMiddleTermSchedulerStrategy {
	return &DefaultMiddleTermSchedulerStrategy{
		memoryRepository:    memoryRepository,
		middleTermTaskQueue: middleTermTaskQueue,
	}
}

type DefaultMiddleTermSchedulerStrategy struct {
	memoryRepository       repository.BaseMemoryRepository
	middleTermTaskQueue    *queue.SchedulerTaskQueue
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
	defer func() {
		servicelocator.GetServiceLocator().EnableCpuInstance(PID) // Libera el cpu que fue notificado que se suspendio el pcb
	}()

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
	req := &dto.PidDto{
		PID: pcb.PID,
	}

	if err := strategy.memoryRepository.InformProcessSuspended(ctx, req); err != nil {
		shared.Logger().ScreenLogger().Error(fmt.Sprintf("failed to free suspend process in memory PID: %d, error: %s", pcb.PID, err))
	}

	cpuInstance := servicelocator.GetServiceLocator().RetrieveCpuInstance(pcb.PID)
	if cpuInstance == nil {
		shared.Logger().ScreenLogger().Error(fmt.Sprintf("failed to find cpu instance with PID: %d to inform suspend", req.PID))
		return
	}
	if err := cpuInstance.RequestProcessInfoDeletion(req); err != nil {
		shared.Logger().ScreenLogger().Error(fmt.Sprintf("failed to request cpu process deletion PID: %d, error: %s", req.PID, err))
		return
	}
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
