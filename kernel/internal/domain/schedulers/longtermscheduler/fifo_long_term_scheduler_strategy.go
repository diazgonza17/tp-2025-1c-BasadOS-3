package longtermscheduler

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	repo "github.com/sisoputnfrba/tp-golang/kernel/internal/repository/memory"
	"strconv"
)

func FifoLongTermSchedulerStrategyFactory(newsChannel chan dto.SchedulerNew) *FifoLongTermSchedulerStrategy {
	return newFifoLongTermSchedulerStrategy(
		repo.MemoryRepositoryFactory(),
		newsChannel,
	)
}

func newFifoLongTermSchedulerStrategy(memoryRepository repository.BaseMemoryRepository, newsChannel chan dto.SchedulerNew) *FifoLongTermSchedulerStrategy {
	return &FifoLongTermSchedulerStrategy{
		memoryRepository: memoryRepository,
		newsChannel:      newsChannel,
	}
}

type FifoLongTermSchedulerStrategy struct {
	memoryRepository repository.BaseMemoryRepository
	newsChannel      chan dto.SchedulerNew
}

// PlanningQueue method Without behavior in fifo strategy
func (fifo *FifoLongTermSchedulerStrategy) PlanningQueue(_ *queue.ProcessQueue) {
	return
}

func (fifo *FifoLongTermSchedulerStrategy) PerformScheduleOperation(susProcessQueue, newProcessQueue, readyProcessQueue *queue.ProcessQueue) {
	nextProcess := susProcessQueue.Peek()
	if nextProcess != nil {
		nextProcess.ChangeStatus(enum.ProcessStatusNew)
		fifo.newsChannel <- dto.SchedulerNew{
			PID:       nextProcess.PID,
			NewStatus: enum.ProcessStatusNew,
			Receiver:  enum.SubModuleLongTermScheduler,
			Producer:  enum.SubModuleLongTermScheduler,
		}
		return
	}

	nextProcess = newProcessQueue.Peek()
	if nextProcess == nil {
		return
	}

	ctx := context.Background()
	memoryRequest := &dto.MemoryAvailabilityRequest{
		PID:     nextProcess.PID,
		PcbSize: nextProcess.Size,
	}
	memoryAvailability, err := fifo.memoryRepository.RequestAvailability(ctx, memoryRequest)
	if err != nil {
		// TODO: Logear error al consultar disponibilidad a la memoria
		return
	}

	if !memoryAvailability.IsAvailable {
		return
	}

	if result := newProcessQueue.Dequeue(nextProcess); result {
		nextProcess.ChangeStatus(enum.ProcessStatusReady)
		readyProcessQueue.Enqueue(nextProcess)
	}
}

func (fifo *FifoLongTermSchedulerStrategy) FinalizeProcess(exitProcessQueue, susReadyProcessQueue, newProcessQueue *queue.ProcessQueue) {
	processToTerminate := exitProcessQueue.Peek()
	if processToTerminate == nil {
		return
	}

	ctx := context.Background()
	memoryRequest := &dto.MemoryProcessTerminationRequest{
		PID: processToTerminate.PID,
	}
	memoryResponse, err := fifo.memoryRepository.InformProcessTermination(ctx, memoryRequest)
	if err != nil {
		// TODO: Logear error al informar a la memoria la terminacion del proceso con tal PID
		return
	}

	if !memoryResponse.Ok {
		// TODO: Logear respuesta negativa de la memoria para terminar un proceso
		return
	}

	if ok := exitProcessQueue.Dequeue(processToTerminate); !ok {
		// TODO: Logear error al desencolar proceso a terminar
		return
	}

	shared.Logger().Info("## PID: " + strconv.Itoa(processToTerminate.PID) + " - Finaliza el proceso")
	processToTerminate.LogMetrics()

	nextProcess := susReadyProcessQueue.Peek()
	if nextProcess == nil {
		// TODO: Loggear no hay procesos en la cola de suspendedReady
		return
	}

	nextProcess.ChangeStatus(enum.ProcessStatusNew)
	newProcessQueue.Enqueue(nextProcess)
	fifo.newsChannel <- dto.SchedulerNew{
		PID:       nextProcess.PID,
		NewStatus: enum.ProcessStatusNew,
		Receiver:  enum.SubModuleLongTermScheduler,
		Producer:  enum.SubModuleLongTermScheduler,
	}
}
