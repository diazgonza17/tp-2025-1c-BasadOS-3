package middletermscheduler

import (
	"context"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/monitors"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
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

	// Scheduler tasks Queue
	Tasks                  *queue.SchedulerTaskQueue
	LongTermSchedulerTasks *queue.SchedulerTaskQueue
}

func NewMiddleTermScheduler(data *InitialData) *MiddleTermScheduler {
	blockedProcessMonitor := monitors.NewMiddleTermMonitor(data.Tasks, data.BlockedProcessQueue)
	return &MiddleTermScheduler{
		blockedProcessQueue:          data.BlockedProcessQueue,
		susBlockedProcessQueue:       data.SusBlockedProcessQueue,
		susReadyProcessQueue:         data.SusReadyProcessQueue,
		blockedProcessMonitor:        blockedProcessMonitor,
		middleTermSchedulerTaskQueue: data.Tasks,
		longTermSchedulerTasks:       data.LongTermSchedulerTasks,
	}
}

type MiddleTermScheduler struct {
	blockedProcessQueue    *queue.ProcessQueue
	susBlockedProcessQueue *queue.ProcessQueue
	susReadyProcessQueue   *queue.ProcessQueue
	blockedProcessMonitor  *monitors.MiddleTermMonitor

	middleTermSchedulerTaskQueue *queue.SchedulerTaskQueue
	longTermSchedulerTasks       *queue.SchedulerTaskQueue
}

func (scheduler *MiddleTermScheduler) StartScheduler(ctx context.Context) {
	defaultMiddleTermSchedulerStrategy := DefaultMiddleTermSchedulerStrategyFactory(scheduler.middleTermSchedulerTaskQueue)
	defaultMiddleTermSchedulerStrategy.SetupStrategy(
		scheduler.blockedProcessQueue,
		scheduler.susBlockedProcessQueue,
		scheduler.susReadyProcessQueue,
		scheduler.longTermSchedulerTasks,
	)

	go scheduler.blockedProcessMonitor.Start(ctx)

	for {
		select {
		case <-scheduler.middleTermSchedulerTaskQueue.AvailableItems:
			nextTask := scheduler.middleTermSchedulerTaskQueue.Peek()
			if nextTask == nil {
				return
			}
			scheduler.middleTermSchedulerTaskQueue.Dequeue(nextTask)

			switch nextTask.ActualStatus {
			case enum.ProcessStatusBlocked:
				if nextTask.NewStatus == enum.ProcessStatusSuspendedBlocked { // Blocked --> SUS_BLOCKED
					defaultMiddleTermSchedulerStrategy.ChangeToSuspendBlockProcess(nextTask.PID)
				}
			case enum.ProcessStatusSuspendedBlocked:
				if nextTask.NewStatus == enum.ProcessStatusSuspendedReady { // SUS_BLOCKED --> SUS_READY
					defaultMiddleTermSchedulerStrategy.ChangeToSuspendReadyProcess(nextTask.PID)
				}
			}
		}
	}
}
