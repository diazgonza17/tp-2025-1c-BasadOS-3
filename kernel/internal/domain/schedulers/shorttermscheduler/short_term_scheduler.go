package shorttermscheduler

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
)

type SchedulerShortTermStrategy interface {
	PerformExecProcessOperation()
	PerformIoRequest(ioRequest *dto.IoRequest)
	UnblockProcess(PID int)
	SetupStrategy(
		readyProcessQueue *queue.ProcessQueue,
		blockedProcessQueue *queue.ProcessQueue,
		runningProcessQueue *queue.ProcessQueue,
		blockedProcessByIoQueue map[string]*queue.ProcessQueue,
	)
}

func NewShortTermScheduler(
	newsChannel chan dto.SchedulerNew,
	readyProcessQueue *queue.ProcessQueue,
	blockedProcessQueue *queue.ProcessQueue,
	execProcessQueue *queue.ProcessQueue,
	exitBlockedProcessQueue *queue.ProcessQueue,
) *ShortTermScheduler {
	return &ShortTermScheduler{
		newsChannel:             newsChannel,
		readyProcessQueue:       readyProcessQueue,
		blockedProcessQueue:     blockedProcessQueue,
		execProcessQueue:        execProcessQueue,
		exitBlockedProcessQueue: exitBlockedProcessQueue,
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
		if schedulerNew.Receiver != enum.SubModuleShortTermScheduler {
			scheduler.newsChannel <- schedulerNew
			continue
		}

		if schedulerNew.ShutDown {
			break
		}

		fmt.Printf("ShortTermScheduler - New message received: %v\n", schedulerNew)
		switch schedulerNew.ActualStatus {
		case enum.ProcessStatusReady: // Ready --> Exec
			if schedulerNew.NewStatus == enum.ProcessStatusExec {
				shortTermStrategy.PerformExecProcessOperation()
			}
		case enum.ProcessStatusBlocked: // Un proceso dejo de estar bloqueado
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
