package shorttermscheduler

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
)

type SchedulerShortTermStrategy interface {
	PerformExecProcessOperation()
	PerformIoRequest(PID int, ioRequest *dto.IoRequest)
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
		switch schedulerNew.NewStatus {
		case enum.ProcessStatusReady:
			shortTermStrategy.PerformExecProcessOperation()
		case enum.ProcessStatusBlocked:
			if schedulerNew.IoRequest != nil {
				shortTermStrategy.PerformIoRequest(schedulerNew.PID, schedulerNew.IoRequest)
			}
			// TODO: Completar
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
