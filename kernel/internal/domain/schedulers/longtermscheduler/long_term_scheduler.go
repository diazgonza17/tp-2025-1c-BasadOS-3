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

		newsChannel: data.LongTermSchedulerNews,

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
	newsChannel chan dto.SchedulerNew
}

func (scheduler *LongTermScheduler) StartScheduler(strategyType enum.SchedulerAlgorithm) {
	// Define la estrategia a utilizar
	longTermSchedulerStrategy := scheduler.retrieveSchedulerStrategy(strategyType)
	strategyInitialData := &StrategyInitialData{
		NewsChannel:       scheduler.newsChannel,
		NewProcessQueue:   scheduler.newProcessQueue,
		ReadyProcessQueue: scheduler.readyProcessQueue,
	}
	longTermSchedulerStrategy.SetupStrategy(strategyInitialData)

	// Comienza a escuchar el canal de novedades
	for schedulerNew := range scheduler.newsChannel {
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("LongTermScheduler - New message received: %v", schedulerNew.ToString()))

		switch schedulerNew.ActualStatus {
		case enum.ProcessStatusNew: // NEW --> READY
			if scheduler.checkSuspendedProcess() {
				scheduler.StartSuspendedReadyProcess()
			} else {
				longTermSchedulerStrategy.StartNewProcess()
			}
		case enum.ProcessStatusSuspendedReady: // SUSPENDED_READY --> READY
			scheduler.StartSuspendedReadyProcess()
		case enum.ProcessStatusExec: // EXEC --> EXIT
			scheduler.FinalizeProcess(schedulerNew.PID)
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

	resultChannel := make(chan bool, 1)
	go func() {
		defer scheduler.susReadyProcessQueue.Mu.Unlock()
		scheduler.susReadyProcessQueue.WaitForItems()
		resultChannel <- true
	}()

	select {
	case <-ctx.Done():
		cancel()
		return false
	case <-resultChannel:
		cancel()
		return true
	}
}

func (scheduler *LongTermScheduler) FinalizeProcess(PID int) {
	scheduler.execProcessQueue.WaitForItems()

	processToTerminate := scheduler.execProcessQueue.FindByPID(PID)
	if processToTerminate == nil {
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("no a process with PID: %d in EXEC queue", PID))
		scheduler.execProcessQueue.Mu.Unlock()
		scheduler.execProcessQueue.ItemReleased()
		return
	}

	go func() {
		ctx := context.Background()
		memoryRequest := &dto.MemoryProcessTerminationRequest{
			PID: processToTerminate.PID,
		}

		memoryResponse, err := scheduler.memoryRepository.InformProcessTermination(ctx, memoryRequest)
		if err != nil {
			shared.Logger().ScreenLogger().Error(fmt.Sprintf("Error informing process termination with memory, PID: %d, error: %s", memoryRequest.PID, err))
			return
		}

		if !memoryResponse.Success {
			shared.Logger().ScreenLogger().Error("longTermScheduler error", "memory app has return a negative reponse while finishin pid: "+strconv.Itoa(processToTerminate.PID))
		}
	}()

	scheduler.execProcessQueue.Dequeue(processToTerminate)
	scheduler.execProcessQueue.Mu.Unlock()
	processToTerminate.ChangeStatus(enum.ProcessStatusExit)

	servicelocator.GetServiceLocator().EnableCpuInstance(PID)

	scheduler.exitProcessQueue.Mu.Lock()
	scheduler.exitProcessQueue.Enqueue(processToTerminate)
	scheduler.exitProcessQueue.Mu.Unlock()
	scheduler.exitProcessQueue.ItemReleased()

	shared.Logger().Info("## PID: " + strconv.Itoa(processToTerminate.PID) + " - finaliza el proceso")
	processToTerminate.LogMetrics()

	scheduler.readyProcessQueue.ItemReleased()
}

func (scheduler *LongTermScheduler) StartSuspendedReadyProcess() {
	ctx := context.Background()
	defer scheduler.susReadyProcessQueue.Mu.Unlock()
	scheduler.susReadyProcessQueue.Mu.Lock()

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
