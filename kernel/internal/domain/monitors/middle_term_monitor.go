package monitors

import (
	"context"
	"fmt"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
)

func NewMiddleTermMonitor(
	taskQueue *queue.SchedulerTaskQueue,
	queueToWatch *queue.ProcessQueue,
) *MiddleTermMonitor {
	return &MiddleTermMonitor{
		middleTermSchedulerTaskQueue: taskQueue,
		blockedProcessQueue:          queueToWatch,
		checkInterval:                monitorCheckInterval,
		stopChan:                     make(chan struct{}),
	}
}

type MiddleTermMonitor struct {
	middleTermSchedulerTaskQueue *queue.SchedulerTaskQueue
	blockedProcessQueue          *queue.ProcessQueue
	checkInterval                time.Duration
	stopChan                     chan struct{}
}

func (monitor *MiddleTermMonitor) Start(ctx context.Context) {
	ticker := time.NewTicker(monitor.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-monitor.stopChan:
			return
		case <-ticker.C:
			monitor.checkQueueForSuspension()
		}
	}
}

func (monitor *MiddleTermMonitor) checkQueueForSuspension() {
	threshold := time.Duration(shared.GetKernelConfig().SuspensionTime) * time.Millisecond

	monitor.blockedProcessQueue.Mu.Lock()
	queueLength := monitor.blockedProcessQueue.Len()
	monitor.blockedProcessQueue.Mu.Unlock()

	if queueLength == 0 {
		return
	}

	// Verificar todos los procesos en la cola
	for i := 0; i < queueLength; i++ {
		monitor.blockedProcessQueue.Mu.Lock()
		pcb := monitor.blockedProcessQueue.RetrieveByIndex(i)
		monitor.blockedProcessQueue.Mu.Unlock()

		if pcb == nil {
			continue
		}

		if timeInBlocked := time.Since(*pcb.UpdatedAt); timeInBlocked > threshold {
			shared.Logger().ScreenLogger().Debug(
				fmt.Sprintf("Process over threshold --> index: %d, pid: %d, blocked_time: %v",
					i, pcb.PID, timeInBlocked),
			)

			// Enviar notificación para suspensión
			middleTermTask := &dto.SchedulerTask{
				PID:          pcb.PID,
				ActualStatus: enum.ProcessStatusBlocked,
				NewStatus:    enum.ProcessStatusSuspendedBlocked,
			}
			monitor.middleTermSchedulerTaskQueue.Enqueue(middleTermTask)
			shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Suspension request sent for PID %d", pcb.PID))
		}
	}
}

func (monitor *MiddleTermMonitor) StopMonitor() {
	close(monitor.stopChan)
}

// TriggerCheck Adicional para forzar una verificación inmediata
func (monitor *MiddleTermMonitor) TriggerCheck() {
	go monitor.checkQueueForSuspension()
}
