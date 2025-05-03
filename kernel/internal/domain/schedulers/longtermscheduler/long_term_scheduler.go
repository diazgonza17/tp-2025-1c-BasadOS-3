package longtermscheduler

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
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

func (scheduler *LongTermScheduler) startScheduler(strategyType string) {
	// Define la estrategia a utilizar
	longTermSchedulerStrategy := scheduler.retrieveSchedulerStrategy(strategyType)

	// Comienza a escuchar el canal de novedades
	for news := range scheduler.newsChannel {
		fmt.Printf("New message received: %s\n", news)
	}
	longTermSchedulerStrategy.PerformScheduleOperation(
		scheduler.newProcessQueue,
		scheduler.readyProcessQueue,
		scheduler.exitProcessQueue,
		scheduler.susReadyQueue,
	)
}

func (scheduler *LongTermScheduler) retrieveSchedulerStrategy(strategyType string) SchedulerLongTermStrategy {
	strategyMap := map[string]SchedulerLongTermStrategy{
		"FIFO": FifoLongTermSchedulerStrategyFactory(),
	}

	if strategy, ok := strategyMap[strategyType]; ok {
		return strategy
	}
	return nil
}
