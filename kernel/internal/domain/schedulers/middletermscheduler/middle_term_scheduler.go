package middletermscheduler

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"log/slog"
	"time"
)

type SchedulerMiddleTermStrategy interface {
	ChangeToSuspendBlockProcess(PID int, blockedThreshold time.Duration)
	ChangeToSuspendReadyProcess(PID int)
}

func NewMiddleTermScheduler(
	newsChannel chan dto.SchedulerNew,
	blockedProcessQueue,
	susBlockedProcessQueue,
	susReadyProcessQueue *queue.ProcessQueue,
	longTermSchedulerNews chan dto.SchedulerNew,
) *MiddleTermScheduler {
	return &MiddleTermScheduler{
		newsChannel:            newsChannel,
		blockedProcessQueue:    blockedProcessQueue,
		susBlockedProcessQueue: susBlockedProcessQueue,
		susReadyProcessQueue:   susReadyProcessQueue,
		longTermSchedulerNews:  longTermSchedulerNews,
	}
}

type MiddleTermScheduler struct {
	newsChannel            chan dto.SchedulerNew
	blockedProcessQueue    *queue.ProcessQueue
	susBlockedProcessQueue *queue.ProcessQueue
	susReadyProcessQueue   *queue.ProcessQueue

	longTermSchedulerNews chan dto.SchedulerNew
}

func (scheduler *MiddleTermScheduler) StartScheduler() {
	defaultMiddleTermSchedulerStrategy := DefaultMiddleTermSchedulerStrategyFactory(scheduler.newsChannel)
	defaultMiddleTermSchedulerStrategy.SetupStrategy(scheduler.blockedProcessQueue, scheduler.susBlockedProcessQueue, scheduler.susReadyProcessQueue, scheduler.longTermSchedulerNews)

	processThreshold := time.Duration(shared.GetKernelConfig().ProcessBlockedThreshold) * time.Second

	for schedulerNew := range scheduler.newsChannel {
		if schedulerNew.ShutDown {
			break
		}

		slog.Info(fmt.Sprintf("MiddleTermScheduler - New message received: %v\n", schedulerNew.ToString()))

		switch schedulerNew.ActualStatus {
		case enum.ProcessStatusBlocked:
			defaultMiddleTermSchedulerStrategy.ChangeToSuspendBlockProcess(schedulerNew.PID, processThreshold)
		case enum.ProcessStatusSuspendedBlocked:
			defaultMiddleTermSchedulerStrategy.ChangeToSuspendReadyProcess(schedulerNew.PID)
		}
	}
}
