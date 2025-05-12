package shorttermscheduler

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
)

type SchedulerShortTermStrategy interface {
	PerformScheduleOperation()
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
}

func (scheduler *ShortTermScheduler) StartScheduler(strategyType enum.SchedulerAlgorithm) {

	// Comienza a escuchar el canal de novedades
	for schedulerNew := range scheduler.newsChannel {
		// Solo escucha los mensajes destinados al long term scheduler
		if schedulerNew.Receiver != enum.SubModuleShortTermScheduler {
			scheduler.newsChannel <- schedulerNew
			continue
		}

		if schedulerNew.ShutDown {
			break
		}

		fmt.Printf("ShortTermScheduler - New message received: %v\n", schedulerNew)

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
