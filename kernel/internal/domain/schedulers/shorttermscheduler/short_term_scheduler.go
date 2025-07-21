package shorttermscheduler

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
)

func NewShortTermScheduler(data *InitialData) *ShortTermScheduler {
	return &ShortTermScheduler{
		memoryRepository:             repo.MemoryRepositoryFactory(),
		interruptConfirmationChannel: data.InterruptConfirmationChan,
		newsChannel:                  data.NewsChannel,
		longTermSchedulerNewsChannel: data.LongTermSchedulerNewsChannel,
		readyProcessQueue:            data.ReadyProcessQueue,
		blockedProcessQueue:          data.BlockedProcessQueue,
		execProcessQueue:             data.ExecProcessQueue,
		exitBlockedProcessQueue:      data.ExitBlockedProcessQueue,
	}
}

type ShortTermScheduler struct {
	memoryRepository             repository.BaseMemoryRepository
	interruptConfirmationChannel chan int
	newsChannel                  chan dto.SchedulerNew
	readyProcessQueue            *queue.ProcessQueue
	blockedProcessQueue          *queue.ProcessQueue
	execProcessQueue             *queue.ProcessQueue
	exitBlockedProcessQueue      *queue.ProcessQueue

	longTermSchedulerNewsChannel chan dto.SchedulerNew

	// Procesos bloqueados por dispositivo io
	blockedProcessByIoQueue map[string]*queue.ProcessQueue
}

func (scheduler *ShortTermScheduler) StartScheduler(strategyType enum.SchedulerAlgorithm) {
	shortTermStrategy := scheduler.retrieveSchedulerStrategy(strategyType)
	shortTermStrategyData := &StrategyInitialData{
		InterruptConfirmationChan: scheduler.interruptConfirmationChannel,
		NewsChannel:               scheduler.newsChannel,
		ReadyProcessQueue:         scheduler.readyProcessQueue,
		BlockedProcessQueue:       scheduler.blockedProcessQueue,
		ExecProcessQueue:          scheduler.execProcessQueue,
		BlockedProcessByIoQueue:   scheduler.blockedProcessByIoQueue,
	}
	shortTermStrategy.SetupStrategy(shortTermStrategyData)

	for {
		select {
		case schedulerNew := <-scheduler.newsChannel:
			shared.Logger().ScreenLogger().Debug(fmt.Sprintf("ShortTermScheduler - New message received: %v", schedulerNew.ToString()))
			//switch schedulerNew.ActualStatus {
			//case enum.ProcessStatusReady: // Ready --> Exec
			//	if schedulerNew.NewStatus == enum.ProcessStatusExec {
			//		shortTermStrategy.PerformExecProcessOperation()
			//	}
			//case enum.ProcessStatusBlocked: // Blocked -->
			//	if schedulerNew.NewStatus == enum.ProcessStatusReady { // --> Ready
			//		scheduler.unblockProcess(schedulerNew.PID)
			//	}
			//case enum.ProcessStatusExec: // Exec --> Blocked
			//	if schedulerNew.IoRequest != nil {
			//		scheduler.performIoRequest(schedulerNew.IoRequest)
			//	}
			//	if schedulerNew.DumpMemoryRequested {
			//		scheduler.performDumpMemory(schedulerNew.PID)
			//	}
			//}
		case <-scheduler.readyProcessQueue.AvailableItemsChannel:
			shouldSchedule := scheduler.performExecuteProcesses()
			if shouldSchedule {
				shortTermStrategy.PerformExecProcessOperation()
			}
		}
	}

}

func (scheduler *ShortTermScheduler) retrieveSchedulerStrategy(strategyType enum.SchedulerAlgorithm) SchedulerShortTermStrategy {
	strategyMap := map[enum.SchedulerAlgorithm]SchedulerShortTermStrategy{
		enum.FifoAlgorithm:              FifoShortTermStrategyFactory(),
		enum.SjfWithoutRemovalAlgorithm: SjfWithoutRemovalShortTermStrategyFactory(),
		enum.SjfWithRemovalAlgorithm:    SjfWithRemovalShortTermStrategyFactory(),
	}

	if strategy, ok := strategyMap[strategyType]; ok {
		return strategy
	}
	return nil
}

func (scheduler *ShortTermScheduler) performIoRequest(ioRequest *dto.IoRequest) {
	scheduler.execProcessQueue.WaitForItems()
	defer func() {
		servicelocator.GetServiceLocator().EnableCpuInstance(ioRequest.PID)
	}()

	processToBlock := scheduler.execProcessQueue.FindByPID(ioRequest.PID)
	if processToBlock == nil {
		scheduler.execProcessQueue.Mu.Unlock()
		scheduler.execProcessQueue.ItemReleased()
		return
	}

	ctx := context.Background()
	ioRepository := servicelocator.GetServiceLocator().ReturnIoInstance(ioRequest.DeviceName)
	if ioRepository == nil {
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("error retrieving io instance: %s", ioRequest.DeviceName))
		scheduler.execProcessQueue.Mu.Unlock()
		scheduler.execProcessQueue.ItemReleased()
		scheduler.forceExitProcess(ioRequest.PID)
		return
	}

	if err := ioRepository.RequestIoOperation(ctx, ioRequest.PID, ioRequest.TimeInMilliseconds); err != nil {
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("error requesting io operation, PID: %d, IO_DEVICE: %s", ioRequest.PID, ioRequest.DeviceName))
		scheduler.execProcessQueue.Mu.Unlock()
		scheduler.execProcessQueue.ItemReleased()
		scheduler.forceExitProcess(ioRequest.PID)
		return
	}
	servicelocator.GetServiceLocator().EnqueueIoRequest(ioRequest)

	shared.Logger().Info("## PID: " + strconv.Itoa(ioRequest.PID) + " - Bloqueado por IO: " + ioRequest.DeviceName)

	scheduler.execProcessQueue.Dequeue(processToBlock)
	scheduler.execProcessQueue.Mu.Unlock()

	processToBlock.ChangeStatus(enum.ProcessStatusBlocked)
	scheduler.blockedProcessQueue.Mu.Lock()
	scheduler.blockedProcessQueue.Enqueue(processToBlock)
	scheduler.blockedProcessQueue.Mu.Unlock()
	scheduler.blockedProcessQueue.ItemReleased()

	// Emite novedad para que siga con la ejecucion de otros procesos en ready
	scheduler.newsChannel <- dto.SchedulerNew{
		ActualStatus: enum.ProcessStatusReady,
		NewStatus:    enum.ProcessStatusExec,
	}
}

func (scheduler *ShortTermScheduler) unblockProcess(PID int) {
	scheduler.blockedProcessQueue.WaitForItems()

	processToReady := scheduler.blockedProcessQueue.FindByPID(PID)
	if processToReady == nil {
		scheduler.blockedProcessQueue.Mu.Unlock()
		return
	}
	scheduler.blockedProcessQueue.Dequeue(processToReady)
	scheduler.blockedProcessQueue.Mu.Unlock()

	processToReady.ChangeStatus(enum.ProcessStatusReady)
	scheduler.readyProcessQueue.Mu.Lock()
	scheduler.readyProcessQueue.Enqueue(processToReady)
	scheduler.readyProcessQueue.Mu.Unlock()

	shortTermNew := dto.SchedulerNew{
		PID:          processToReady.PID,
		ActualStatus: enum.ProcessStatusReady,
		NewStatus:    enum.ProcessStatusExec,
		Receiver:     enum.SubModuleShortTermScheduler,
	}
	go func() {
		scheduler.newsChannel <- shortTermNew
	}()
	scheduler.readyProcessQueue.ItemReleased()
}

func (scheduler *ShortTermScheduler) performDumpMemory(PID int) {
	scheduler.execProcessQueue.WaitForItems()

	processToBlock := scheduler.execProcessQueue.FindByPID(PID)
	if processToBlock == nil {
		scheduler.execProcessQueue.Mu.Unlock()
		return
	}

	request := &dto.PidDto{PID: PID}
	if err := scheduler.memoryRepository.DumpOperation(context.Background(), request); err != nil {
		scheduler.execProcessQueue.Mu.Unlock()
		scheduler.execProcessQueue.ItemReleased()
		scheduler.forceExitProcess(request.PID)
		shared.Logger().ScreenLogger().Error("failed to dump memory operation: " + err.Error())
	}

	scheduler.execProcessQueue.Dequeue(processToBlock)
	scheduler.execProcessQueue.Mu.Unlock()
	servicelocator.GetServiceLocator().EnableCpuInstance(PID)

	shared.Logger().Info("## PID: " + strconv.Itoa(PID) + " - Bloqueado por dump memory")
	processToBlock.ChangeStatus(enum.ProcessStatusBlocked)
	scheduler.blockedProcessQueue.Mu.Lock()
	scheduler.blockedProcessQueue.Enqueue(processToBlock)
	scheduler.blockedProcessQueue.Mu.Unlock()
	scheduler.blockedProcessQueue.ItemReleased()
}

func (scheduler *ShortTermScheduler) forceExitProcess(PID int) {
	go func() {
		scheduler.longTermSchedulerNewsChannel <- dto.SchedulerNew{
			PID:          PID,
			ActualStatus: enum.ProcessStatusExec,
			NewStatus:    enum.ProcessStatusExit,
		}
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("ForceExitProcess - PID: %d", PID))
	}()
}

func (scheduler *ShortTermScheduler) performExecuteProcesses() bool {
	scheduler.readyProcessQueue.Mu.Lock()
	defer scheduler.readyProcessQueue.Mu.Unlock()

	for {
		serviceLocator := servicelocator.GetServiceLocator()
		if !serviceLocator.HasUnusedCpus() {
			return true
		}

		// Toma un proceso en ready
		processToExecute := scheduler.readyProcessQueue.Peek()
		if processToExecute == nil {
			return false
		}

		// Obtengo una instancia de cpu para asignarle el proceso
		cpuInstance := serviceLocator.RetrieveCpuInstance(processToExecute.PID)
		if cpuInstance == nil {
			shared.Logger().ScreenLogger().Debug(fmt.Sprintf("there is no cpu instance available"))
			return true
		}

		// Despacho el proceso, en caso de error libero la cpu y reintento
		dispatchProcessRequest := &dto.DispatchProcessRequest{
			PID:                  processToExecute.PID,
			PC:                   processToExecute.PC,
			InstructionsFileName: processToExecute.InstructionsFileName,
		}
		if err := cpuInstance.DispatchProcess(dispatchProcessRequest); err != nil {
			shared.Logger().ScreenLogger().Debug(
				fmt.Sprintf("error dispatching PID: %d to cpu: %s error: %s", processToExecute.PID, cpuInstance.GetID(), err.Error()),
			)
			serviceLocator.EnableCpuInstance(processToExecute.PID)
			continue
		}

		// Ready --> Exec
		scheduler.readyProcessQueue.Dequeue(processToExecute)
		processToExecute.ChangeStatus(enum.ProcessStatusExec)

		scheduler.execProcessQueue.Mu.Lock()
		scheduler.execProcessQueue.Enqueue(processToExecute)
		scheduler.execProcessQueue.Mu.Unlock()
		scheduler.execProcessQueue.ItemReleased()
	}
}
