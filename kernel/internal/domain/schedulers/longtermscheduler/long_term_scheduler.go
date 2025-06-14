package longtermscheduler

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"log/slog"
	"time"
)

type InitialData struct {
	// Process Queues
	NewProcessQueue   *queue.ProcessQueue
	ReadyProcessQueue *queue.ProcessQueue
	ExecProcessQueue  *queue.ProcessQueue
	ExitProcessQueue  *queue.ProcessQueue
	SusReadyQueue     *queue.ProcessQueue

	// Channels News
	LongTermSchedulerNews  chan dto.SchedulerNew
	ShortTermSchedulerNews chan dto.SchedulerNew
}

type SchedulerLongTermStrategy interface {
	StartNewProcess()
	StartSuspendedReadyProcess()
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

func NewLongTermScheduler(data *InitialData) *LongTermScheduler {
	return &LongTermScheduler{
		newProcessQueue:   data.NewProcessQueue,
		readyProcessQueue: data.ReadyProcessQueue,
		execProcessQueue:  data.ExecProcessQueue,
		exitProcessQueue:  data.ExitProcessQueue,
		susReadyQueue:     data.SusReadyQueue,

		newsChannel:            data.LongTermSchedulerNews,
		shortTermSchedulerNews: data.ShortTermSchedulerNews,
	}
}

type LongTermScheduler struct {
	// Process Queues
	newProcessQueue   *queue.ProcessQueue
	readyProcessQueue *queue.ProcessQueue
	execProcessQueue  *queue.ProcessQueue
	exitProcessQueue  *queue.ProcessQueue
	susReadyQueue     *queue.ProcessQueue

	// Scheduler channel News
	newsChannel            chan dto.SchedulerNew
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
		slog.Info(fmt.Sprintf("LongTermScheduler - New message received: %v\n", schedulerNew.ToString()))

		switch schedulerNew.ActualStatus {
		case enum.ProcessStatusNew: // NEW --> READY
			if !scheduler.thereIsSuspendedReadyProcess() {
				longTermSchedulerStrategy.StartNewProcess()
			} else {
				longTermSchedulerStrategy.StartSuspendedReadyProcess()
			}
		case enum.ProcessStatusSuspendedReady: // SUS_READY --> READY
			longTermSchedulerStrategy.StartSuspendedReadyProcess()
		case enum.ProcessStatusExec: // EXEC --> EXIT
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

func (scheduler *LongTermScheduler) thereIsSuspendedReadyProcess() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

	resultChannel := make(chan bool, 1)
	go func() {
		defer scheduler.susReadyQueue.Mu.Unlock()
		scheduler.susReadyQueue.WaitForItems()
		resultChannel <- true
	}()

	select {
	case <-ctx.Done():
		cancel()
		return false
	case <-resultChannel:
		cancel()
		return true
	}
}
