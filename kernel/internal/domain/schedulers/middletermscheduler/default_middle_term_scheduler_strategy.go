package middletermscheduler

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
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
	memoryRepository       repository.BaseMemoryRepository
	newChannel             chan dto.SchedulerNew
	blockedProcessQueue    *queue.ProcessQueue
	susBlockedProcessQueue *queue.ProcessQueue
	susReadyProcessQueue   *queue.ProcessQueue
}

func (s *DefaultMiddleTermSchedulerStrategy) ChangeToSuspendBlockProcess(PID int, blockedThreshold time.Duration) {
	shared.Logger().Info("Suspending process", "PID", PID)

	pcb := s.blockedProcessQueue.FindByPID(PID)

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

	ctx := context.Background()
	req := &dto.FreeMemorySpaceRequest{
		PID: pcb.PID,
	}

	_, err := s.memoryRepository.FreeMemorySpace(ctx, req)
	if err != nil {
		shared.Logger().Error("Failed to free memory for process",
			"PID", pcb.PID,
			"error", err,
		)
	}
}

func (s *DefaultMiddleTermSchedulerStrategy) ChangeToSuspendReadyProcess(PID int) {
	shared.Logger().Info("Suspending process", "PID", PID)

	pcb := s.susBlockedProcessQueue.FindByPID(PID)

	if pcb.Status != enum.ProcessStatusSuspendedBlocked {
		return
	}

	shared.Logger().Info("Suspending ready process due to IO finished",
		"PID", pcb.PID,
	)

	s.susBlockedProcessQueue.Dequeue(pcb)

	pcb.ChangeStatus(enum.ProcessStatusSuspendedReady)

	s.susReadyProcessQueue.Enqueue(pcb)
}
