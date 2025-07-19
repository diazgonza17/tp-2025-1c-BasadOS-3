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

		newsChannel:            data.LongTermSchedulerNews,
		shortTermSchedulerNews: data.ShortTermSchedulerNews,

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
	newsChannel            chan dto.SchedulerNew
	shortTermSchedulerNews chan dto.SchedulerNew
}

func (scheduler *LongTermScheduler) StartScheduler(strategyType enum.SchedulerAlgorithm) {
	// Define la estrategia a utilizar
	longTermSchedulerStrategy := scheduler.retrieveSchedulerStrategy(strategyType)
	strategyInitialData := &StrategyInitialData{
		NewsChannel:            scheduler.newsChannel,
		NewProcessQueue:        scheduler.newProcessQueue,
		ReadyProcessQueue:      scheduler.readyProcessQueue,
		ShortTermSchedulerNews: scheduler.shortTermSchedulerNews,
	}
	longTermSchedulerStrategy.SetupStrategy(strategyInitialData)

	// Comienza a escuchar el canal de novedades
	for schedulerNew := range scheduler.newsChannel {
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("LongTermScheduler - New message received: %v", schedulerNew.ToString()))

		switch schedulerNew.ActualStatus {
		case enum.ProcessStatusNew: // NEW --> READY
			if !scheduler.thereIsSuspendedReadyProcess() {
				longTermSchedulerStrategy.StartNewProcess()
			} else {
				scheduler.StartSuspendedReadyProcess()
			}
		case enum.ProcessStatusSuspendedReady: // SUSPENDED_READY --> READY
			scheduler.StartSuspendedReadyProcess()
		case enum.ProcessStatusExec: // EXEC --> EXIT
			if schedulerNew.NewStatus == enum.ProcessStatusExit {
				scheduler.FinalizeProcess(schedulerNew.PID)
			}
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

func (scheduler *LongTermScheduler) thereIsSuspendedReadyProcess() bool {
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
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("There is not a process with PID: %d in EXEC queue", PID))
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

	shared.Logger().Info("## PID: " + strconv.Itoa(processToTerminate.PID) + " - Finaliza el proceso")
	processToTerminate.LogMetrics()

	nextProcess := scheduler.susReadyProcessQueue.Peek()
	if nextProcess == nil {
		return
	}

	// Aviso al scheduler de corto plazo que siga planificando
	go func() {
		scheduler.newsChannel <- dto.SchedulerNew{
			PID:          nextProcess.PID,
			ActualStatus: enum.ProcessStatusSuspendedReady,
			NewStatus:    enum.ProcessStatusReady,
		}
	}()

	// Aviso al scheduler de corto plazo que siga planificando
	go func() {
		scheduler.shortTermSchedulerNews <- dto.SchedulerNew{
			ActualStatus: enum.ProcessStatusReady,
			NewStatus:    enum.ProcessStatusExec,
		}
	}()
}

func (scheduler *LongTermScheduler) StartSuspendedReadyProcess() {
	ctx := context.Background()

	nextProcess := scheduler.susReadyProcessQueue.Peek()
	if nextProcess != nil {
		scheduler.susReadyProcessQueue.Mu.Lock()
		scheduler.susReadyProcessQueue.Dequeue(nextProcess)
		scheduler.susReadyProcessQueue.Mu.Unlock()

		nextProcess.ChangeStatus(enum.ProcessStatusReady)
		scheduler.readyProcessQueue.Mu.Lock()
		scheduler.readyProcessQueue.Enqueue(nextProcess)
		scheduler.readyProcessQueue.Mu.Unlock()

		request := &dto.PidDto{
			PID: nextProcess.PID,
		}
		err := scheduler.memoryRepository.InformProcessResumed(ctx, request)
		if err != nil {
			shared.Logger().ScreenLogger().Error(fmt.Sprintf("error resuming process in memory, error: %s", err.Error()))
			return
		}

		scheduler.shortTermSchedulerNews <- dto.SchedulerNew{
			PID:          nextProcess.PID,
			ActualStatus: enum.ProcessStatusReady,
			NewStatus:    enum.ProcessStatusExec,
			Receiver:     enum.SubModuleShortTermScheduler,
		}
		scheduler.readyProcessQueue.ItemReleased()
		return
	}
	scheduler.susReadyProcessQueue.Mu.Unlock()

	nextProcess = scheduler.readyProcessQueue.Peek()
	if nextProcess != nil {
		scheduler.shortTermSchedulerNews <- dto.SchedulerNew{
			PID:          nextProcess.PID,
			ActualStatus: enum.ProcessStatusReady,
			NewStatus:    enum.ProcessStatusExec,
			Receiver:     enum.SubModuleShortTermScheduler,
		}
	}
}
