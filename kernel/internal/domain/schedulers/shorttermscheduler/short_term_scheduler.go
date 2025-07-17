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

	// Comienza a escuchar el canal de novedades
	for schedulerNew := range scheduler.newsChannel {
		shared.Logger().ScreenLogger().Debug("ShortTermScheduler --> received message: ", schedulerNew.ToString())

		switch schedulerNew.ActualStatus {
		case enum.ProcessStatusReady: // Ready --> Exec
			if schedulerNew.NewStatus == enum.ProcessStatusExec {
				shortTermStrategy.PerformExecProcessOperation()
			}
		case enum.ProcessStatusBlocked: // Blocked -->
			if schedulerNew.NewStatus == enum.ProcessStatusReady { // --> Ready
				scheduler.unblockProcess(schedulerNew.PID)
			}
			if schedulerNew.NewStatus == enum.ProcessStatusExit { // --> Exit
				shared.Logger().Info(fmt.Sprintf("PID: %d was moved to EXIT", schedulerNew.PID))
			}
		case enum.ProcessStatusExec: // Exec --> Blocked
			if schedulerNew.IoRequest != nil {
				scheduler.performIoRequest(schedulerNew.IoRequest)
			}
			if schedulerNew.DumpMemoryRequested {
				scheduler.performDumpMemory(schedulerNew.PID)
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

	processToBlock := scheduler.execProcessQueue.FindByPID(ioRequest.PID)
	if processToBlock == nil {
		scheduler.execProcessQueue.Mu.Unlock()
		return
	}
	scheduler.execProcessQueue.Dequeue(processToBlock)
	scheduler.execProcessQueue.Mu.Unlock()

	processToBlock.ChangeStatus(enum.ProcessStatusBlocked)
	scheduler.blockedProcessQueue.Mu.Lock()
	scheduler.blockedProcessQueue.Enqueue(processToBlock)
	scheduler.blockedProcessQueue.Mu.Unlock()
	scheduler.blockedProcessQueue.ItemReleased()

	shared.Logger().Info("## PID: " + strconv.Itoa(ioRequest.PID) + " - Bloqueado por IO: " + ioRequest.DeviceName)
	servicelocator.GetServiceLocator().EnableCpuInstance(ioRequest.PID)

	ctx := context.Background()
	ioRepository := servicelocator.GetServiceLocator().ReturnIoInstance(ioRequest.DeviceName)
	if ioRepository == nil {
		return
	}
	if err := ioRepository.RequestIoOperation(ctx, ioRequest.PID, ioRequest.TimeInMilliseconds); err != nil {
		servicelocator.GetServiceLocator().EnqueueIoRequest(ioRequest)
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

	scheduler.execProcessQueue.Dequeue(processToBlock)
	scheduler.execProcessQueue.Mu.Unlock()
	servicelocator.GetServiceLocator().EnableCpuInstance(PID)

	processToBlock.ChangeStatus(enum.ProcessStatusBlocked)
	scheduler.blockedProcessQueue.Mu.Lock()
	scheduler.blockedProcessQueue.Enqueue(processToBlock)
	scheduler.blockedProcessQueue.Mu.Unlock()
	scheduler.blockedProcessQueue.ItemReleased()

	shared.Logger().Info("## PID: " + strconv.Itoa(PID) + " - Bloqueado por dump memory")

	request := &dto.PidDto{PID: PID}
	if err := scheduler.memoryRepository.DumpOperation(context.Background(), request); err != nil {
		shared.Logger().Error("Failed to dump memory operation: " + err.Error())
		scheduler.newsChannel <- dto.SchedulerNew{
			PID:          PID,
			ActualStatus: enum.ProcessStatusBlocked,
			NewStatus:    enum.ProcessStatusExit,
		}
	}
}
