package longtermscheduler

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"log/slog"
)

type SchedulerLongTermStrategy interface {
	PlanningQueue(newProcessQueue *queue.ProcessQueue)
	PerformScheduleOperation(susProcessQueue, newProcessQueue, readyProcessQueue *queue.ProcessQueue)
	FinalizeProcess(exitProcessQueue, susReadyProcessQueue, newProcessQueue *queue.ProcessQueue)
}

func NewLongTermScheduler(
	newsChannel chan dto.SchedulerNew,
	newProcessQueue, readyProcessQueue, exitProcessQueue, susReadyQueue *queue.ProcessQueue,
) *LongTermScheduler {
	return &LongTermScheduler{
		newsChannel:       newsChannel,
		newProcessQueue:   newProcessQueue,
		readyProcessQueue: readyProcessQueue,
		exitProcessQueue:  exitProcessQueue,
		susReadyQueue:     susReadyQueue,
	}
}

type LongTermScheduler struct {
	newsChannel       chan dto.SchedulerNew
	newProcessQueue   *queue.ProcessQueue
	readyProcessQueue *queue.ProcessQueue
	exitProcessQueue  *queue.ProcessQueue
	susReadyQueue     *queue.ProcessQueue
}

func (scheduler *LongTermScheduler) StartScheduler(strategyType enum.SchedulerAlgorithm) {
	// Define la estrategia a utilizar
	longTermSchedulerStrategy := scheduler.retrieveSchedulerStrategy(strategyType)
	shared.Logger().Info("Long term scheduler started", "StrategyType:"+strategyType.String())

	// Comienza a escuchar el canal de novedades
	for schedulerNew := range scheduler.newsChannel {
		// Solo escucha los mensajes destinados al long term scheduler
		if schedulerNew.Receiver != enum.SubModuleLongTermScheduler {
			scheduler.newsChannel <- schedulerNew
			continue
		}

		if schedulerNew.ShutDown {
			break
		}

		slog.Info(fmt.Sprintf("LongTermScheduler - New message received: %v\n", schedulerNew))

		switch schedulerNew.NewStatus {
		case enum.ProcessStatusNew:
			longTermSchedulerStrategy.PerformScheduleOperation(scheduler.susReadyQueue, scheduler.newProcessQueue, scheduler.readyProcessQueue)
		case enum.ProcessStatusExit:
			longTermSchedulerStrategy.FinalizeProcess(scheduler.exitProcessQueue, scheduler.susReadyQueue, scheduler.newProcessQueue)
		}
	}

}

func (scheduler *LongTermScheduler) retrieveSchedulerStrategy(strategyType enum.SchedulerAlgorithm) SchedulerLongTermStrategy {
	strategyMap := map[enum.SchedulerAlgorithm]SchedulerLongTermStrategy{
		enum.FifoAlgorithm: FifoLongTermSchedulerStrategyFactory(scheduler.newsChannel),
	}

	if strategy, ok := strategyMap[strategyType]; ok {
		return strategy
	}
	return nil
}
