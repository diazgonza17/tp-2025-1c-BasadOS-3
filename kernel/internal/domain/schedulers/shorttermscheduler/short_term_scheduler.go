package shorttermscheduler

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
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

func (scheduler *ShortTermScheduler) StartScheduler(strategyType enum.SchedulerAlgorithm) {

	// Comienza a escuchar el canal de novedades
	for schedulerNew := range scheduler.newsChannel {
		// Solo escucha los mensajes destinados al long term scheduler
		if schedulerNew.Receiver != enum.SubModuleShortTermScheduler {
			scheduler.newsChannel <- schedulerNew
			continue
		}

		if schedulerNew.ShutDown {
			break
		}

		fmt.Printf("ShortTermScheduler - New message received: %v\n", schedulerNew)

	}

}
