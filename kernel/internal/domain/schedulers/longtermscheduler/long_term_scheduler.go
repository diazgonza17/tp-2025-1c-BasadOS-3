package longtermscheduler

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

func NewLongTermScheduler(data *InitialData) *LongTermScheduler {
	return &LongTermScheduler{
		newProcessQueue:      data.NewProcessQueue,
		readyProcessQueue:    data.ReadyProcessQueue,
		execProcessQueue:     data.ExecProcessQueue,
		exitProcessQueue:     data.ExitProcessQueue,
		susReadyProcessQueue: data.SusReadyQueue,

		newsChannel:      data.LongTermSchedulerNews,
		schedulerTasks:   data.LongTermSchedulerTasks,
		memoryRepository: repo.MemoryRepositoryFactory(),
	}
}

type LongTermScheduler struct {
	memoryRepository repository.BaseMemoryRepository

	// Process Queues
	newProcessQueue      *queue.ProcessQueue
	readyProcessQueue    *queue.ProcessQueue
	execProcessQueue     *queue.ProcessQueue
	exitProcessQueue     *queue.ProcessQueue
	susReadyProcessQueue *queue.ProcessQueue

	// Scheduler channel News
	newsChannel    chan dto.SchedulerNew
	schedulerTasks *queue.SchedulerTaskQueue
}

func (scheduler *LongTermScheduler) StartScheduler(strategyType enum.SchedulerAlgorithm) {
	strategy := scheduler.retrieveSchedulerStrategy(strategyType)
	strategyInitialData := &StrategyInitialData{
		NewsChannel:       scheduler.newsChannel,
		NewProcessQueue:   scheduler.newProcessQueue,
		ReadyProcessQueue: scheduler.readyProcessQueue,
	}
	strategy.SetupStrategy(strategyInitialData)

	for {
		select {
		case <-scheduler.schedulerTasks.AvailableItems:
			nextTask := scheduler.schedulerTasks.Peek()
			if nextTask == nil {
				return
			}

			switch nextTask.ActualStatus {
			case enum.ProcessStatusExec:
				scheduler.FinalizeProcess(nextTask.PID) // EXEC --> EXIT
			case enum.ProcessStatusSuspendedReady:
				scheduler.StartSuspendedReadyProcess() // SUSPENDED_READY --> READY
			}
		case <-scheduler.newProcessQueue.AvailableItemsChannel:
			if scheduler.checkSuspendedProcess() {
				scheduler.StartSuspendedReadyProcess()
				break
			}
			strategy.StartNewProcess() // NEW --> READY
		}
	}

}

func (scheduler *LongTermScheduler) retrieveSchedulerStrategy(strategyType enum.SchedulerAlgorithm) SchedulerLongTermStrategy {
	strategyMap := map[enum.SchedulerAlgorithm]SchedulerLongTermStrategy{
		enum.FifoAlgorithm: FifoLongTermSchedulerStrategyFactory(),
		enum.SpfAlgorithm:  SpfLongTermSchedulerFactory(),
	}

	if strategy, ok := strategyMap[strategyType]; ok {
		return strategy
	}
	return nil
}

func (scheduler *LongTermScheduler) checkSuspendedProcess() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	resultChannel := make(chan bool, 1)
	go func() {
		scheduler.susReadyProcessQueue.WaitForItems()
		defer scheduler.susReadyProcessQueue.Mu.Unlock()
		resultChannel <- true
	}()

	select {
	case <-ctx.Done():
		return false
	case <-resultChannel:
		return true
	}
}

func (scheduler *LongTermScheduler) FinalizeProcess(PID int) {
	scheduler.execProcessQueue.Mu.Lock()
	defer scheduler.execProcessQueue.Mu.Unlock()

	processToTerminate := scheduler.execProcessQueue.FindByPID(PID)
	if processToTerminate == nil {
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("no a process with PID: %d in EXEC queue", PID))
		scheduler.execProcessQueue.ItemReleased()
		return
	}

	ctx := context.Background()
	memoryRequest := &dto.MemoryProcessTerminationRequest{
		PID: processToTerminate.PID,
	}

	if _, err := scheduler.memoryRepository.InformProcessTermination(ctx, memoryRequest); err != nil {
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Error informing process termination with memory, PID: %d, error: %s", memoryRequest.PID, err))
		return
	}

	scheduler.execProcessQueue.Dequeue(processToTerminate)
	processToTerminate.ChangeStatus(enum.ProcessStatusExit)

	servicelocator.GetServiceLocator().EnableCpuInstance(PID)

	scheduler.exitProcessQueue.Mu.Lock()
	scheduler.exitProcessQueue.Enqueue(processToTerminate)
	scheduler.exitProcessQueue.Mu.Unlock()
	scheduler.exitProcessQueue.ItemReleased()

	shared.Logger().Info("## PID: " + strconv.Itoa(processToTerminate.PID) + " - finaliza el proceso")
	processToTerminate.LogMetrics()

	// TODO: Agregar que siga metiendo procesos NEW --> READY
	scheduler.readyProcessQueue.ItemReleased()
}

func (scheduler *LongTermScheduler) StartSuspendedReadyProcess() {
	ctx := context.Background()
	scheduler.susReadyProcessQueue.Mu.Lock()
	defer scheduler.susReadyProcessQueue.Mu.Unlock()

	nextProcess := scheduler.susReadyProcessQueue.Peek()
	if nextProcess != nil {
		scheduler.susReadyProcessQueue.Dequeue(nextProcess)

		if err := scheduler.memoryRepository.InformProcessResumed(ctx, &dto.PidDto{
			PID: nextProcess.PID,
		}); err != nil {
			shared.Logger().ScreenLogger().Error(fmt.Sprintf("error resuming process in memory, error: %s", err.Error()))
			scheduler.susReadyProcessQueue.ItemReleased()
			return
		}

		nextProcess.ChangeStatus(enum.ProcessStatusReady)
		scheduler.readyProcessQueue.Mu.Lock()
		scheduler.readyProcessQueue.Enqueue(nextProcess)
		scheduler.readyProcessQueue.Mu.Unlock()
		scheduler.readyProcessQueue.ItemReleased()
	}

}
