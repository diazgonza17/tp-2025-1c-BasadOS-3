package middletermscheduler

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"log/slog"
)

type MiddleTermScheduler struct {
	eventChannel     chan dto.SchedulerMiddle
	blockedQueue     *queue.ProcessQueue
	suspendedBlocked *queue.ProcessQueue
	memoryManager    *memorymanager.Manager
}

func NewMiddleTermScheduler(
	eventChannel chan dto.SchedulerMiddle,
	blockedQueue, suspendedBlocked *queue.ProcessQueue,
	memoryManager *memorymanager.Manager,
) *MiddleTermScheduler {
	return &MiddleTermScheduler{
		newsChannel:      newsChannel,
		blockedQueue:     blockedQueue,
		suspendedBlocked: suspendedBlocked,
		memoryManager:    memoryManager,
	}
}

type SchedulerMiddle struct {
	Type        enum.MiddleTermEventType
	ProcessInfo *dto.ProcessInfo
	ShutDown    bool
}

func (s *MiddleTermScheduler) StartScheduler() {
	shared.Logger().Info("Middle term scheduler started")

	for event := range s.eventChannel {
		if event.ShutDown {
			break
		}

		slog.Info(fmt.Sprintf("MiddleTermScheduler - New event received: %v", event))

		switch event.Type {
		case enum.MiddleTermEventSuspendProcess:
			s.suspendProcess(event.ProcessInfo)
		}
	}
}

func (s *MiddleTermScheduler) suspendProcess(pcb *dto.ProcessInfo) {
	shared.Logger().Info("Suspending process", "PID", pcb.PID)

	// Aquí podrías tener una lógica para elegir qué proceso suspender según métricas (tiempo bloqueado, etc.)

	// Quitar de la cola BLOCKED
	s.blockedQueue.RemoveByPID(pcb.PID)

	// Cambiar estado
	pcb.Status = enum.ProcessStatusSuspendedBlocked

	// Agregar a la cola SUSPENDED_BLOCKED
	s.suspendedBlocked.Enqueue(pcb)

	// Liberar memoria
	err := s.memoryManager.ReleaseMemory(pcb)
	if err != nil {
		shared.Logger().Error("Failed to release memory", "error", err)
	}
}
