package shorttermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"log/slog"
)

type SchedulerShortTermStrategy interface {
	PerformExecProcessOperation()
	PerformIoRequest(ioRequest *dto.IoRequest)
	UnblockProcess(PID int)
	SetupStrategy(
		readyProcessQueue, blockedProcessQueue, execProcessQueue *queue.ProcessQueue,
		blockedProcessByIoQueue map[string]*queue.ProcessQueue,
	)
}

type InitialData struct {
	NewsChannel chan dto.SchedulerNew

	ReadyProcessQueue       *queue.ProcessQueue
	BlockedProcessQueue     *queue.ProcessQueue
	ExecProcessQueue        *queue.ProcessQueue
	ExitBlockedProcessQueue *queue.ProcessQueue
}

func NewShortTermScheduler(data *InitialData) *ShortTermScheduler {
	return &ShortTermScheduler{
		newsChannel:             data.NewsChannel,
		readyProcessQueue:       data.ReadyProcessQueue,
		blockedProcessQueue:     data.BlockedProcessQueue,
		execProcessQueue:        data.ExecProcessQueue,
		exitBlockedProcessQueue: data.ExitBlockedProcessQueue,
	}
}

type ShortTermScheduler struct {
	newsChannel             chan dto.SchedulerNew
	readyProcessQueue       *queue.ProcessQueue
	blockedProcessQueue     *queue.ProcessQueue
	execProcessQueue        *queue.ProcessQueue
	exitBlockedProcessQueue *queue.ProcessQueue

	// Procesos blockeados por dispositivo io
	blockedProcessByIoQueue map[string]*queue.ProcessQueue
}

func (scheduler *ShortTermScheduler) StartScheduler(strategyType enum.SchedulerAlgorithm) {
	shortTermStrategy := scheduler.retrieveSchedulerStrategy(strategyType)
	shortTermStrategy.SetupStrategy(
		scheduler.readyProcessQueue,
		scheduler.blockedProcessQueue,
		scheduler.execProcessQueue,
		scheduler.blockedProcessByIoQueue,
	)

	// Comienza a escuchar el canal de novedades
	for schedulerNew := range scheduler.newsChannel {
		slog.Info("ShortTermScheduler --> received message: ", schedulerNew.ToString())
		if schedulerNew.ShutDown {
			break
		}

		switch schedulerNew.ActualStatus {
		case enum.ProcessStatusReady: // Ready --> Exec
			if schedulerNew.NewStatus == enum.ProcessStatusExec {
				shortTermStrategy.PerformExecProcessOperation()
			}
		case enum.ProcessStatusBlocked: // Blocked --> Ready
			if schedulerNew.NewStatus == enum.ProcessStatusReady {
				shortTermStrategy.UnblockProcess(schedulerNew.PID)
			}
		case enum.ProcessStatusExec:
			if schedulerNew.IoRequest != nil {
				shortTermStrategy.PerformIoRequest(schedulerNew.IoRequest)
			}
		}
	}

}

func (scheduler *ShortTermScheduler) retrieveSchedulerStrategy(strategyType enum.SchedulerAlgorithm) SchedulerShortTermStrategy {
	strategyMap := map[enum.SchedulerAlgorithm]SchedulerShortTermStrategy{
		enum.FifoAlgorithm: FifoShortTermStrategyFactory(scheduler.newsChannel),
	}

	if strategy, ok := strategyMap[strategyType]; ok {
		return strategy
	}
	return nil
}
