package monitors

import (
	"fmt"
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
		stop:        false,
	}
}

type MiddleTermMonitor struct {
	newsChannel chan dto.SchedulerNew
	queue       *queue.ProcessQueue
	stop        bool
}

func (monitor *MiddleTermMonitor) CheckQueue() {
	threshold := time.Duration(shared.GetKernelConfig().SuspensionTime) * time.Millisecond

	i := 0
	for !monitor.stop {
		monitor.queue.Mu.Lock()
		pcb := monitor.queue.RetrieveByIndex(i)
		monitor.queue.Mu.Unlock()
		if pcb == nil {
			continue
		}
		timeInBlocked := time.Since(*pcb.UpdatedAt)
		if timeInBlocked > threshold {
			shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Process over threshold --> index: %d, pid: %d", i, pcb.PID))
			monitor.newsChannel <- dto.SchedulerNew{
				PID:          pcb.PID,
				ActualStatus: enum.ProcessStatusBlocked,
				NewStatus:    enum.ProcessStatusSuspendedBlocked,
				Receiver:     enum.SubModuleMiddleTermScheduler,
				Producer:     enum.SubModuleMiddleTermMonitor,
			}
		}

		if monitor.queue.Len() <= 0 {
			continue
		}
		i = (i + 1) % monitor.queue.Len()
	}
}

func (monitor *MiddleTermMonitor) StopMonitor() {
	monitor.stop = true
}
