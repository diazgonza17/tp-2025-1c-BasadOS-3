package middletermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
)

func NewMiddleTermScheduler(
	newsChannel chan dto.SchedulerNew,
	readyProcessQueue *queue.Queue[*entity.PCB],
	blockedProcessQueue *queue.Queue[*entity.PCB],
	susReadyProcessQueue *queue.Queue[*entity.PCB],
	susBlockedProcessQueue *queue.Queue[*entity.PCB],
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
	readyProcessQueue      *queue.Queue[*entity.PCB]
	blockedProcessQueue    *queue.Queue[*entity.PCB]
	susReadyProcessQueue   *queue.Queue[*entity.PCB]
	susBlockedProcessQueue *queue.Queue[*entity.PCB]
}
