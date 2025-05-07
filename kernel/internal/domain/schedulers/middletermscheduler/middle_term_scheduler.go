package middletermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
)

func NewMiddleTermScheduler(
	newsChannel chan dto.SchedulerNew,
	readyProcessQueue *queue.ProcessQueue,
	blockedProcessQueue *queue.ProcessQueue,
	susReadyProcessQueue *queue.ProcessQueue,
	susBlockedProcessQueue *queue.ProcessQueue,
) *MiddleTermScheduler {
	return &MiddleTermScheduler{
		newsChannel:            newsChannel,
		readyProcessQueue:      readyProcessQueue,
		blockedProcessQueue:    blockedProcessQueue,
		susBlockedProcessQueue: susBlockedProcessQueue,
		susReadyProcessQueue:   susReadyProcessQueue,
	}
}

type MiddleTermScheduler struct {
	newsChannel            chan dto.SchedulerNew
	readyProcessQueue      *queue.ProcessQueue
	blockedProcessQueue    *queue.ProcessQueue
	susReadyProcessQueue   *queue.ProcessQueue
	susBlockedProcessQueue *queue.ProcessQueue
}
