package middletermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	repo "github.com/sisoputnfrba/tp-golang/kernel/internal/repository/memory"
	"time"
)

func DefaultMiddleTermSchedulerStrategyFactory(newsChannel chan dto.SchedulerNew) *DefaultMiddleTermSchedulerStrategy {
	return newDefaultMiddleTermSchedulerStrategy(
		repo.MemoryRepositoryFactory(),
		newsChannel,
	)
}

func newDefaultMiddleTermSchedulerStrategy(memoryRepository repository.BaseMemoryRepository, newChannel chan dto.SchedulerNew) *DefaultMiddleTermSchedulerStrategy {
	return &DefaultMiddleTermSchedulerStrategy{
		memoryRepository: memoryRepository,
		newChannel:       newChannel,
	}
}

type DefaultMiddleTermSchedulerStrategy struct {
	memoryRepository repository.BaseMemoryRepository
	newChannel       chan dto.SchedulerNew
}

func (s *MiddleTermScheduler) SuspendProcess(pcb *entity.PCB, blockedThreshold time.Duration) {
	shared.Logger().Info("Suspending process", "PID", pcb.PID)

	if pcb.Status != enum.ProcessStatusBlocked || pcb.UpdatedAt == nil {
		return
	}

	timeInBlocked := time.Since(*pcb.UpdatedAt)
	if timeInBlocked < blockedThreshold {
		return
	}

	shared.Logger().Info("Suspending process due to prolonged time in BLOCKED",
		"PID", pcb.PID,
		"blocked_duration", timeInBlocked.String(),
	)

	s.blockedProcessQueue.Dequeue(pcb)

	pcb.ChangeStatus(enum.ProcessStatusSuspendedBlocked)

	s.susBlockedProcessQueue.Enqueue(pcb)

	//if err := s.memoryManager.ReleaseMemory(pcb); err != nil {
	//	shared.Logger().Error("Failed to release memory for process",
	//		"PID", pcb.PID,
	//		"error", err,
	//	)
	//}
}
