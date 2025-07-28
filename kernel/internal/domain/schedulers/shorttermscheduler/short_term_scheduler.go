package shorttermscheduler

import (
	"context"
	"fmt"
	"sync"
	"time"

	"strconv"

	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/servicelocator"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	repo "github.com/sisoputnfrba/tp-golang/kernel/internal/repository/memory"
)

func NewShortTermScheduler(data *InitialData) *ShortTermScheduler {
	blockedProcessByIo := make(map[string]*queue.ProcessQueue)

	return &ShortTermScheduler{
		memoryRepository:             repo.MemoryRepositoryFactory(),
		interruptConfirmationChannel: data.InterruptConfirmationChan,
		newsChannel:                  data.NewsChannel,
		longTermSchedulerNewsChannel: data.LongTermSchedulerNewsChannel,
		readyProcessQueue:            data.ReadyProcessQueue,
		blockedProcessQueue:          data.BlockedProcessQueue,
		execProcessQueue:             data.ExecProcessQueue,
		exitBlockedProcessQueue:      data.ExitBlockedProcessQueue,
		schedulerTasks:               data.SchedulerTask,
		blockedProcessByIoQueue:      blockedProcessByIo,

		// IO Timeout management
		ioTimeouts:      make(map[int]*time.Timer),
		ioTimeoutsMutex: &sync.RWMutex{},
	}
}

type ShortTermScheduler struct {
	interruptConfirmationChannel chan int
	newsChannel                  chan dto.SchedulerNew
	longTermSchedulerNewsChannel chan dto.SchedulerNew
	readyProcessQueue            *queue.ProcessQueue
	blockedProcessQueue          *queue.ProcessQueue
	execProcessQueue             *queue.ProcessQueue
	exitBlockedProcessQueue      *queue.ProcessQueue
	schedulerTasks               *queue.SchedulerTaskQueue
	memoryRepository             repository.BaseMemoryRepository

	// Procesos bloqueados por dispositivo io
	blockedProcessByIoQueue map[string]*queue.ProcessQueue

	// IO Timeout management
	ioTimeouts      map[int]*time.Timer // Map PID -> Timer for IO operations
	ioTimeoutsMutex *sync.RWMutex       // Mutex to protect ioTimeouts map
}

func (scheduler *ShortTermScheduler) StartScheduler(strategyType enum.SchedulerAlgorithm) {
	shortTermStrategy := scheduler.retrieveSchedulerStrategy(strategyType)
	shortTermStrategyData := &StrategyInitialData{
		InterruptConfirmationChan: scheduler.interruptConfirmationChannel,
		NewsChannel:               scheduler.newsChannel,
		ReadyProcessQueue:         scheduler.readyProcessQueue,
		BlockedProcessQueue:       scheduler.blockedProcessQueue,
		ExecProcessQueue:          scheduler.execProcessQueue,
	}
	shortTermStrategy.SetupStrategy(shortTermStrategyData)

	for {
		select {
		case <-scheduler.schedulerTasks.AvailableItems:
			nextTask := scheduler.schedulerTasks.Peek()
			if nextTask == nil {
				continue
			}
			scheduler.schedulerTasks.Dequeue(nextTask)

			switch nextTask.ActualStatus {
			case enum.ProcessStatusExec: // Exec --> Blocked
				if nextTask.IoRequest != nil {
					scheduler.performIoRequest(nextTask.IoRequest)
					continue
				}
				if nextTask.DumpMemoryRequested {
					scheduler.performDumpMemory(nextTask.PID)
					continue
				}
			case enum.ProcessStatusBlocked: // Blocked --> Ready
				scheduler.unblockProcess(nextTask.PID)
			}
		case <-scheduler.readyProcessQueue.AvailableItemsChannel:
			scheduler.scheduleAvailableCpus(shortTermStrategy)
			shortTermStrategy.PerformExecProcessOperation()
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
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("error retrieving io instance: %s. It is in use or it doesnt exist", ioRequest.DeviceName))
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

	// ✅ NUEVO: Iniciar timeout para la operación de IO
	scheduler.startIoTimeout(ioRequest.PID, ioRequest.DeviceName)

	// Emite novedad para que siga con la ejecucion de otros procesos en ready
	scheduler.readyProcessQueue.ItemReleased()
}

func (scheduler *ShortTermScheduler) unblockProcess(PID int) {
	scheduler.blockedProcessQueue.WaitForItems()

	processToReady := scheduler.blockedProcessQueue.FindByPID(PID)
	if processToReady == nil {
		scheduler.blockedProcessQueue.Mu.Unlock()
		scheduler.blockedProcessQueue.ItemReleased()
		return
	}

	// ✅ NUEVO: Cancelar timeout de IO si existe
	scheduler.cancelIoTimeout(PID)

	scheduler.blockedProcessQueue.Dequeue(processToReady)
	scheduler.blockedProcessQueue.Mu.Unlock()

	processToReady.ChangeStatus(enum.ProcessStatusReady)
	scheduler.readyProcessQueue.Mu.Lock()
	scheduler.readyProcessQueue.Enqueue(processToReady)
	scheduler.readyProcessQueue.Mu.Unlock()

	shared.Logger().Info(fmt.Sprintf("## PID: %d - Desbloqueado exitosamente de IO", PID))
	scheduler.readyProcessQueue.ItemReleased()
}

func (scheduler *ShortTermScheduler) performDumpMemory(PID int) {
	scheduler.execProcessQueue.WaitForItems()

	processToBlock := scheduler.execProcessQueue.FindByPID(PID)
	if processToBlock == nil {
		scheduler.execProcessQueue.Mu.Unlock()
		scheduler.blockedProcessQueue.ItemReleased()
		return
	}

	request := &dto.PidDto{PID: PID}
	if err := scheduler.memoryRepository.DumpOperation(context.Background(), request); err != nil {
		scheduler.execProcessQueue.Mu.Unlock()
		scheduler.execProcessQueue.ItemReleased()
		scheduler.forceExitProcess(request.PID)
		shared.Logger().ScreenLogger().Error("failed to dump memory operation: " + err.Error())
		return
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
	// ✅ NUEVO: Cancelar timeout de IO si existe
	scheduler.cancelIoTimeout(PID)

	scheduler.longTermSchedulerNewsChannel <- dto.SchedulerNew{
		PID:          PID,
		ActualStatus: enum.ProcessStatusExec,
		NewStatus:    enum.ProcessStatusExit,
	}

	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("PID: %d was force to exit", PID))
}

// PerformExecProcessOperation It takes the next proceses in ready
// queue and change its status to "Exec". Then it dispatches the pcb to cpu
func (scheduler *ShortTermScheduler) scheduleAvailableCpus(strategy SchedulerShortTermStrategy) {
	for {
		serviceLocator := servicelocator.GetServiceLocator()
		if !serviceLocator.HasAvailableCpus() {
			return
		}

		// Toma un proceso en ready
		processToExecute := strategy.RetrieveNextProcessToExecute()
		if processToExecute == nil {
			return
		}

		// Obtengo una instancia de cpu para asignarle el proceso
		cpuInstance := serviceLocator.RetrieveCpuInstance(processToExecute.PID)
		if cpuInstance == nil {
			shared.Logger().ScreenLogger().Debug(fmt.Sprintf("there is no cpu instance available"))
			return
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
		scheduler.readyProcessQueue.Mu.Lock()
		scheduler.readyProcessQueue.Dequeue(processToExecute)
		scheduler.readyProcessQueue.Mu.Unlock()

		processToExecute.ChangeStatus(enum.ProcessStatusExec)

		scheduler.execProcessQueue.Mu.Lock()
		scheduler.execProcessQueue.Enqueue(processToExecute)
		scheduler.execProcessQueue.Mu.Unlock()
		scheduler.execProcessQueue.ItemReleased()
	}
}

// startIoTimeout starts a timeout for an IO operation
func (scheduler *ShortTermScheduler) startIoTimeout(pid int, deviceName string) {
	scheduler.ioTimeoutsMutex.Lock()
	defer scheduler.ioTimeoutsMutex.Unlock()

	// Cancel existing timeout if any
	if existingTimer, exists := scheduler.ioTimeouts[pid]; exists {
		existingTimer.Stop()
		delete(scheduler.ioTimeouts, pid)
	}

	// Create new timeout
	timer := time.AfterFunc(ioOperationTimeout, func() {
		shared.Logger().ScreenLogger().Error(
			fmt.Sprintf("IO Timeout: PID %d no recibió respuesta de dispositivo %s en %v - terminando proceso",
				pid, deviceName, ioOperationTimeout))

		// Remove from blocked processes and force exit
		scheduler.removeBlockedProcessAndExit(pid)

		// Clean up timeout
		scheduler.ioTimeoutsMutex.Lock()
		delete(scheduler.ioTimeouts, pid)
		scheduler.ioTimeoutsMutex.Unlock()
	})

	scheduler.ioTimeouts[pid] = timer
	shared.Logger().ScreenLogger().Debug(
		fmt.Sprintf("IO Timeout iniciado para PID %d en dispositivo %s (timeout: %v)",
			pid, deviceName, ioOperationTimeout))
}

// cancelIoTimeout cancels an IO timeout if it exists
func (scheduler *ShortTermScheduler) cancelIoTimeout(pid int) {
	scheduler.ioTimeoutsMutex.Lock()
	defer scheduler.ioTimeoutsMutex.Unlock()

	if timer, exists := scheduler.ioTimeouts[pid]; exists {
		timer.Stop()
		delete(scheduler.ioTimeouts, pid)
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("IO Timeout cancelado para PID %d", pid))
	}
}

// removeBlockedProcessAndExit removes a process from blocked queue and forces it to exit
func (scheduler *ShortTermScheduler) removeBlockedProcessAndExit(pid int) {
	// Try to find and remove from blocked queue
	scheduler.blockedProcessQueue.Mu.Lock()
	processToExit := scheduler.blockedProcessQueue.FindByPID(pid)
	if processToExit != nil {
		scheduler.blockedProcessQueue.Dequeue(processToExit)
		shared.Logger().Info(fmt.Sprintf("## PID: %d - Terminado por timeout de IO", pid))
	}
	scheduler.blockedProcessQueue.Mu.Unlock()

	// Force exit the process (this will also cancel the timeout)
	if processToExit != nil {
		scheduler.forceExitProcess(pid)
		// Enable CPU instance that was being used
		servicelocator.GetServiceLocator().EnableCpuInstance(pid)
	}
}

// cleanupAllIoTimeouts cancels all active IO timeouts (useful for cleanup)
func (scheduler *ShortTermScheduler) cleanupAllIoTimeouts() {
	scheduler.ioTimeoutsMutex.Lock()
	defer scheduler.ioTimeoutsMutex.Unlock()

	for pid, timer := range scheduler.ioTimeouts {
		timer.Stop()
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("IO Timeout limpiado para PID %d", pid))
	}

	// Clear the map
	scheduler.ioTimeouts = make(map[int]*time.Timer)
	shared.Logger().ScreenLogger().Debug("Todos los timeouts de IO han sido limpiados")
}
