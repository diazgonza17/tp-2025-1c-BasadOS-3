package middletermscheduler

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"log/slog"
	"time"
)

type SchedulerMiddleTermStrategy interface {
	SuspendProcess(pcb *entity.PCB, blockedThreshold time.Duration)
}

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

func (scheduler *MiddleTermScheduler) StartScheduler() {
	shared.Logger().Info("Middle term scheduler started")

	for schedulerNew := range scheduler.newsChannel {
		if schedulerNew.Receiver != enum.SubModuleMiddleTermScheduler {
			scheduler.newsChannel <- schedulerNew
			continue
		}

		if schedulerNew.ShutDown {
			break
		}

		slog.Info(fmt.Sprintf("MiddleTermScheduler - New message received: %v\n", schedulerNew))

		switch schedulerNew.NewStatus {
		case enum.ProcessStatusBlocked:
		}
	}

}
