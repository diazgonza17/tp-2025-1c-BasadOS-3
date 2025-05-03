package shorttermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
)

func NewShortTermScheduler(
	newsChannel chan dto.SchedulerNew,
	readyProcessQueue *queue.Queue[*entity.PCB],
	blockedProcessQueue *queue.Queue[*entity.PCB],
	execProcessQueue *queue.Queue[*entity.PCB],
	exitBlockedProcessQueue *queue.Queue[*entity.PCB],
) *ShortTermScheduler {
	return &ShortTermScheduler{
		newsChannel:             newsChannel,
		readyProcessQueue:       readyProcessQueue,
		blockedProcessQueue:     blockedProcessQueue,
		execProcessQueue:        execProcessQueue,
		exitBlockedProcessQueue: exitBlockedProcessQueue,
	}
}

type ShortTermScheduler struct {
	newsChannel             chan dto.SchedulerNew
	readyProcessQueue       *queue.Queue[*entity.PCB]
	blockedProcessQueue     *queue.Queue[*entity.PCB]
	execProcessQueue        *queue.Queue[*entity.PCB]
	exitBlockedProcessQueue *queue.Queue[*entity.PCB]
}
