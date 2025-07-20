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
	newsChannel chan dto.SchedulerNew,
	queueToWatch *queue.ProcessQueue,
) *MiddleTermMonitor {
	return &MiddleTermMonitor{
		newsChannel: newsChannel,
		queue:       queueToWatch,
		stopChan:    make(chan struct{}),
	}
}

type MiddleTermMonitor struct {
	newsChannel chan dto.SchedulerNew
	queue       *queue.ProcessQueue
	stopChan    chan struct{}
}

func (monitor *MiddleTermMonitor) Start(ctx context.Context) {
	// Configurar el intervalo de verificación (por ejemplo, cada 100ms)
	checkInterval := time.Duration(100) * time.Millisecond
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	shared.Logger().ScreenLogger().Debug("Middle Term Monitor started")

	for {
		select {
		case <-ctx.Done():
			shared.Logger().ScreenLogger().Debug("Middle Term Monitor stopped by context")
			return
		case <-monitor.stopChan:
			shared.Logger().ScreenLogger().Debug("Middle Term Monitor stopped by signal")
			return
		case <-ticker.C:
			monitor.checkQueueForSuspension()
		}
	}
}

func (monitor *MiddleTermMonitor) checkQueueForSuspension() {
	threshold := time.Duration(shared.GetKernelConfig().SuspensionTime) * time.Millisecond

	monitor.queue.Mu.Lock()
	queueLength := monitor.queue.Len()
	monitor.queue.Mu.Unlock()

	if queueLength == 0 {
		return
	}

	// Verificar todos los procesos en la cola
	for i := 0; i < queueLength; i++ {
		monitor.queue.Mu.Lock()
		pcb := monitor.queue.RetrieveByIndex(i)
		monitor.queue.Mu.Unlock()

		if pcb == nil {
			continue
		}

		timeInBlocked := time.Since(*pcb.UpdatedAt)
		if timeInBlocked > threshold {
			shared.Logger().ScreenLogger().Debug(
				fmt.Sprintf("Process over threshold --> index: %d, pid: %d, blocked_time: %v",
					i, pcb.PID, timeInBlocked))

			// Enviar notificación para suspensión
			select {
			case monitor.newsChannel <- dto.SchedulerNew{
				PID:          pcb.PID,
				ActualStatus: enum.ProcessStatusBlocked,
				NewStatus:    enum.ProcessStatusSuspendedBlocked,
				Receiver:     enum.SubModuleMiddleTermScheduler,
				Producer:     enum.SubModuleMiddleTermMonitor,
			}:
				shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Suspension request sent for PID %d", pcb.PID))
			default:
				shared.Logger().ScreenLogger().Warn(fmt.Sprintf("Failed to send suspension request for PID %d - channel full", pcb.PID))
			}
		}
	}
}

func (monitor *MiddleTermMonitor) StopMonitor() {
	close(monitor.stopChan)
}

// Método adicional para forzar una verificación inmediata
func (monitor *MiddleTermMonitor) TriggerCheck() {
	go monitor.checkQueueForSuspension()
}
