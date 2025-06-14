package longtermscheduler

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"log/slog"
)

type SchedulerLongTermStrategy interface {
	PerformScheduleOperation()
	FinalizeProcess(PID int)
	SetupStrategy(
		newProcessQueue,
		readyProcessQueue,
		execProcessQueue,
		susReadyProcessQueue,
		exitProcessQueue *queue.ProcessQueue,
		shortTermSchedulerNews chan dto.SchedulerNew,
	)
}

func NewLongTermScheduler(
	newsChannel chan dto.SchedulerNew,
	newProcessQueue, readyProcessQueue, execProcessQueue, exitProcessQueue, susReadyQueue *queue.ProcessQueue,
	shortTermSchedulerNews chan dto.SchedulerNew,
) *LongTermScheduler {
	return &LongTermScheduler{
		newsChannel:            newsChannel,
		newProcessQueue:        newProcessQueue,
		readyProcessQueue:      readyProcessQueue,
		execProcessQueue:       execProcessQueue,
		exitProcessQueue:       exitProcessQueue,
		susReadyQueue:          susReadyQueue,
		shortTermSchedulerNews: shortTermSchedulerNews,
	}
}

type LongTermScheduler struct {
	newsChannel       chan dto.SchedulerNew
	newProcessQueue   *queue.ProcessQueue
	readyProcessQueue *queue.ProcessQueue
	execProcessQueue  *queue.ProcessQueue
	exitProcessQueue  *queue.ProcessQueue
	susReadyQueue     *queue.ProcessQueue

	shortTermSchedulerNews chan dto.SchedulerNew
}

func (scheduler *LongTermScheduler) StartScheduler(strategyType enum.SchedulerAlgorithm) {
	// Define la estrategia a utilizar
	longTermSchedulerStrategy := scheduler.retrieveSchedulerStrategy(strategyType)

	longTermSchedulerStrategy.SetupStrategy(
		scheduler.newProcessQueue,
		scheduler.readyProcessQueue,
		scheduler.execProcessQueue,
		scheduler.susReadyQueue,
		scheduler.exitProcessQueue,
		scheduler.shortTermSchedulerNews,
	)

	// Comienza a escuchar el canal de novedades
	for schedulerNew := range scheduler.newsChannel {
		if schedulerNew.ShutDown {
			break
		}

		slog.Info(fmt.Sprintf("LongTermScheduler - New message received: %v\n", schedulerNew.ToString()))

		switch schedulerNew.ActualStatus {
		case enum.ProcessStatusNew, enum.ProcessStatusSuspendedReady:
			longTermSchedulerStrategy.PerformScheduleOperation()
		case enum.ProcessStatusExec:
			if schedulerNew.NewStatus == enum.ProcessStatusExit {
				longTermSchedulerStrategy.FinalizeProcess(schedulerNew.PID)
			}
		}
	}

}

func (scheduler *LongTermScheduler) retrieveSchedulerStrategy(strategyType enum.SchedulerAlgorithm) SchedulerLongTermStrategy {
	strategyMap := map[enum.SchedulerAlgorithm]SchedulerLongTermStrategy{
		enum.FifoAlgorithm: FifoLongTermSchedulerStrategyFactory(scheduler.newsChannel),
		enum.SpfAlgorithm:  SpfLongTermSchedulerFactory(scheduler.newsChannel),
	}

	if strategy, ok := strategyMap[strategyType]; ok {
		return strategy
	}
	return nil
}
