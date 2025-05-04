package longtermscheduler

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
)

type SchedulerLongTermStrategy interface {
	PlanifyQueue(newProcessQueue *queue.Queue[*entity.PCB])
	PerformScheduleOperation(newProcessQueue, readyProcessQueue, exitProcessQueue, susReadyQueue *queue.Queue[*entity.PCB])
}

func NewLongTermScheduler(
	newsChannel chan dto.SchedulerNew,
	newProcessQueue, readyProcessQueue, exitProcessQueue, susReadyQueue *queue.Queue[*entity.PCB],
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
	newProcessQueue   *queue.Queue[*entity.PCB]
	readyProcessQueue *queue.Queue[*entity.PCB]
	exitProcessQueue  *queue.Queue[*entity.PCB]
	susReadyQueue     *queue.Queue[*entity.PCB]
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

		fmt.Printf("LongTermScheduler - New message received: %v\n", schedulerNew)

		longTermSchedulerStrategy.PerformScheduleOperation(
			scheduler.newProcessQueue,
			scheduler.readyProcessQueue,
			scheduler.exitProcessQueue,
			scheduler.susReadyQueue,
		)
	}

}

func (scheduler *LongTermScheduler) retrieveSchedulerStrategy(strategyType enum.SchedulerAlgorithm) SchedulerLongTermStrategy {
	strategyMap := map[enum.SchedulerAlgorithm]SchedulerLongTermStrategy{
		enum.FifoAlgorithm: FifoLongTermSchedulerStrategyFactory(),
	}

	if strategy, ok := strategyMap[strategyType]; ok {
		return strategy
	}
	return nil
}
