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
	longTermSchedulerTasks *queue.SchedulerTaskQueue
}

func (strategy *DefaultMiddleTermSchedulerStrategy) SetupStrategy(
	blockedProcessQueue *queue.ProcessQueue,
	susBlockedProcessQueue *queue.ProcessQueue,
	susReadyProcessQueue *queue.ProcessQueue,
	longTermSchedulerTasks *queue.SchedulerTaskQueue,
) {
	strategy.susReadyProcessQueue = susReadyProcessQueue
	strategy.susBlockedProcessQueue = susBlockedProcessQueue
	strategy.blockedProcessQueue = blockedProcessQueue
	strategy.longTermSchedulerTasks = longTermSchedulerTasks
}

func (strategy *DefaultMiddleTermSchedulerStrategy) ChangeToSuspendBlockProcess(PID int) {
	shared.Logger().Info("Suspending process", "PID", PID)
	defer func() {
		servicelocator.GetServiceLocator().EnableCpuInstance(PID)
	}()

	pcb := strategy.blockedProcessQueue.FindByPID(PID)
	if pcb == nil {
		// TODO: loggear que no encontre el pcb
		return
	}

	if pcb.Status != enum.ProcessStatusBlocked || pcb.UpdatedAt == nil {
		return
	}

	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Suspending process due to prolonged time in BLOCKED, PID: %d, BLOCKED_DURATION: %s", pcb.PID, time.Since(*pcb.UpdatedAt).String()))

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

	cpuInstances := servicelocator.GetServiceLocator().RetrieveAllCpuInstances()
	if cpuInstances == nil {
		shared.Logger().ScreenLogger().Error(fmt.Sprintf("failed to find cpus to inform suspension of PID: %d", req.PID))
		return
	}

	strategy.informProcessSuspension(req, cpuInstances)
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

	suspendedReadyTask := &dto.SchedulerTask{
		PID:          PID,
		ActualStatus: enum.ProcessStatusSuspendedReady,
		NewStatus:    enum.ProcessStatusReady,
	}
	strategy.longTermSchedulerTasks.Enqueue(suspendedReadyTask)
}

func (strategy *DefaultMiddleTermSchedulerStrategy) informProcessSuspension(request *dto.PidDto, cpuInstances []repository.BaseCpuRepository) {
	for i := range cpuInstances {
		if err := cpuInstances[i].RequestProcessInfoDeletion(request); err != nil {
			shared.Logger().ScreenLogger().Error(fmt.Sprintf("failed to request cpu process deletion PID: %d, error: %s", request.PID, err))
		}
	}
}
