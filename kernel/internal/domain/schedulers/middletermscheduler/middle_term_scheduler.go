package middletermscheduler

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/monitors"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"time"
)

type SchedulerMiddleTermStrategy interface {
	ChangeToSuspendBlockProcess(PID int, blockedThreshold time.Duration)
	ChangeToSuspendReadyProcess(PID int)
}

type InitialData struct {
	// Process Queues
	BlockedProcessQueue    *queue.ProcessQueue
	SusBlockedProcessQueue *queue.ProcessQueue
	SusReadyProcessQueue   *queue.ProcessQueue

	// Channels News
	NewsChannel           chan dto.SchedulerNew
	LongTermSchedulerNews chan dto.SchedulerNew
}

func NewMiddleTermScheduler(data *InitialData) *MiddleTermScheduler {
	blockedProcessMonitor := monitors.NewMiddleTermMonitor(data.NewsChannel, data.BlockedProcessQueue)
	return &MiddleTermScheduler{
		newsChannel:            data.NewsChannel,
		blockedProcessQueue:    data.BlockedProcessQueue,
		susBlockedProcessQueue: data.SusBlockedProcessQueue,
		susReadyProcessQueue:   data.SusReadyProcessQueue,
		blockedProcessMonitor:  blockedProcessMonitor,
		longTermSchedulerNews:  data.LongTermSchedulerNews,
	}
}

type MiddleTermScheduler struct {
	newsChannel            chan dto.SchedulerNew
	blockedProcessQueue    *queue.ProcessQueue
	susBlockedProcessQueue *queue.ProcessQueue
	susReadyProcessQueue   *queue.ProcessQueue
	blockedProcessMonitor  *monitors.MiddleTermMonitor

	longTermSchedulerNews chan dto.SchedulerNew
}

func (scheduler *MiddleTermScheduler) StartScheduler() {
	defaultMiddleTermSchedulerStrategy := DefaultMiddleTermSchedulerStrategyFactory(scheduler.newsChannel)
	defaultMiddleTermSchedulerStrategy.SetupStrategy(scheduler.blockedProcessQueue, scheduler.susBlockedProcessQueue, scheduler.susReadyProcessQueue, scheduler.longTermSchedulerNews)
	go scheduler.blockedProcessMonitor.CheckQueue()

	for schedulerNew := range scheduler.newsChannel {
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("MiddleTermScheduler - New message received: %v", schedulerNew.ToString()))

		switch schedulerNew.ActualStatus {
		case enum.ProcessStatusBlocked:
			if schedulerNew.NewStatus == enum.ProcessStatusSuspendedBlocked { // Blocked --> SUS_BLOCKED
				defaultMiddleTermSchedulerStrategy.ChangeToSuspendBlockProcess(schedulerNew.PID)
			}
		case enum.ProcessStatusSuspendedBlocked:
			if schedulerNew.NewStatus == enum.ProcessStatusSuspendedReady { // SUS_BLOCKED --> SUS_READY
				defaultMiddleTermSchedulerStrategy.ChangeToSuspendReadyProcess(schedulerNew.PID)
			}
		}
	}
}
