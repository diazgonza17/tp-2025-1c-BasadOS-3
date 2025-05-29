package monitors

import (
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"time"
)

func NewMiddleTermMonitor(
	newsChannel chan dto.SchedulerNew,
	queueToWatch *queue.ProcessQueue,
) *MiddleTermMonitor {
	return &MiddleTermMonitor{
		newsChannel: newsChannel,
		queue:       queueToWatch,
	}
}

type MiddleTermMonitor struct {
	newsChannel chan dto.SchedulerNew
	queue       *queue.ProcessQueue
}

func (monitor *MiddleTermMonitor) CheckQueue() {
	actualQueueLen := monitor.queue.Len()
	threshold := time.Duration(shared.GetKernelConfig().ProcessBlockedThreshold) * time.Second

	for i := 0; i < actualQueueLen; i++ {
		pcb := monitor.queue.RetrieveByIndex(i)
		if pcb == nil {
			continue
		}
		timeInBlocked := time.Since(*pcb.UpdatedAt)
		if timeInBlocked < threshold {
			monitor.newsChannel <- dto.SchedulerNew{
				PID:          pcb.PID,
				ShutDown:     false,
				ActualStatus: enum.ProcessStatusBlocked,
				NewStatus:    enum.ProcessStatusSuspendedBlocked,
				Receiver:     enum.SubModuleMiddleTermScheduler,
			}
		}
	}
}
