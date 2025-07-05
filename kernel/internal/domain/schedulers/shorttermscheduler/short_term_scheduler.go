package shorttermscheduler

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/servicelocator"
	"log/slog"
	"strconv"
)

func NewShortTermScheduler(data *InitialData) *ShortTermScheduler {
	return &ShortTermScheduler{
		interruptConfirmationChannel: data.InterruptConfirmationChan,
		newsChannel:                  data.NewsChannel,
		readyProcessQueue:            data.ReadyProcessQueue,
		blockedProcessQueue:          data.BlockedProcessQueue,
		execProcessQueue:             data.ExecProcessQueue,
		exitBlockedProcessQueue:      data.ExitBlockedProcessQueue,
	}
}

type ShortTermScheduler struct {
	interruptConfirmationChannel chan int
	newsChannel                  chan dto.SchedulerNew
	readyProcessQueue            *queue.ProcessQueue
	blockedProcessQueue          *queue.ProcessQueue
	execProcessQueue             *queue.ProcessQueue
	exitBlockedProcessQueue      *queue.ProcessQueue

	// Procesos blockeados por dispositivo io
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
		slog.Info("ShortTermScheduler --> received message: ", schedulerNew.ToString())

		switch schedulerNew.ActualStatus {
		case enum.ProcessStatusReady: // Ready --> Exec
			if schedulerNew.NewStatus == enum.ProcessStatusExec {
				shortTermStrategy.PerformExecProcessOperation()
			}
		case enum.ProcessStatusBlocked: // Blocked --> Ready
			if schedulerNew.NewStatus == enum.ProcessStatusReady {
				scheduler.UnblockProcess(schedulerNew.PID)
			}
		case enum.ProcessStatusExec:
			if schedulerNew.IoRequest != nil {
				scheduler.PerformIoRequest(schedulerNew.IoRequest)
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

func (scheduler *ShortTermScheduler) PerformIoRequest(ioRequest *dto.IoRequest) {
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

func (scheduler *ShortTermScheduler) UnblockProcess(PID int) {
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
