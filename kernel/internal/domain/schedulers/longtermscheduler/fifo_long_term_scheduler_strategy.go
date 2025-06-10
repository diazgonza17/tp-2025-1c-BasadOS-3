package longtermscheduler

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/servicelocator"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	repo "github.com/sisoputnfrba/tp-golang/kernel/internal/repository/memory"
	"log/slog"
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
	newProcessQueue      *queue.ProcessQueue
	readyProcessQueue    *queue.ProcessQueue
	execProcessQueue     *queue.ProcessQueue
	susReadyProcessQueue *queue.ProcessQueue
	exitProcessQueue     *queue.ProcessQueue

	memoryRepository       repository.BaseMemoryRepository
	newsChannel            chan dto.SchedulerNew
	shortTermSchedulerNews chan dto.SchedulerNew
}

func (fifo *FifoLongTermSchedulerStrategy) SetupStrategy(
	newProcessQueue,
	readyProcessQueue,
	execProcessQueue,
	susReadyProcessQueue,
	exitProcessQueue *queue.ProcessQueue,
	shortTermSchedulerNews chan dto.SchedulerNew,
) {
	fifo.newProcessQueue = newProcessQueue
	fifo.readyProcessQueue = readyProcessQueue
	fifo.execProcessQueue = execProcessQueue
	fifo.susReadyProcessQueue = susReadyProcessQueue
	fifo.exitProcessQueue = exitProcessQueue
	fifo.shortTermSchedulerNews = shortTermSchedulerNews
}

func (fifo *FifoLongTermSchedulerStrategy) StartNewProcess() {
	fifo.newProcessQueue.WaitForItems()

	nextProcess := fifo.newProcessQueue.Peek()
	if nextProcess == nil {
		slog.Debug("No se encontraron procesos en la cola NEW")
		fifo.newProcessQueue.Mu.Unlock()
		return
	}

	ctx := context.Background()
	memoryRequest := &dto.MemoryAvailabilityRequest{
		PID:                 nextProcess.PID,
		PcbSize:             nextProcess.Size,
		InstructionFilePath: nextProcess.InstructionsFileName,
	}

	memoryAvailability, err := fifo.memoryRepository.RequestAvailability(ctx, memoryRequest)
	if err != nil {
		slog.Error("Error requesting new process availability with memory app", err)
		return
	}

	if !memoryAvailability.IsAvailable {
		slog.Error("PID: ", memoryRequest.PID, " not allowed by memory")
		fifo.newProcessQueue.Mu.Unlock()

		return
	}

	fifo.newProcessQueue.Dequeue(nextProcess)
	fifo.newProcessQueue.Mu.Unlock()

	nextProcess.ChangeStatus(enum.ProcessStatusReady)
	fifo.readyProcessQueue.Mu.Lock()
	fifo.readyProcessQueue.Enqueue(nextProcess)
	fifo.readyProcessQueue.Mu.Unlock()

	fifo.shortTermSchedulerNews <- dto.SchedulerNew{
		PID:          nextProcess.PID,
		ActualStatus: enum.ProcessStatusReady,
		NewStatus:    enum.ProcessStatusExec,
		Receiver:     enum.SubModuleShortTermScheduler,
	}
	fifo.readyProcessQueue.ItemReleased()
}

func (fifo *FifoLongTermSchedulerStrategy) StartSuspendedReadyProcess() {
	fifo.susReadyProcessQueue.WaitForItems() // It waits for items available in the queue

	nextProcess := fifo.susReadyProcessQueue.Peek()
	if nextProcess != nil {
		fifo.susReadyProcessQueue.Dequeue(nextProcess)
		fifo.susReadyProcessQueue.Mu.Unlock()

		nextProcess.ChangeStatus(enum.ProcessStatusReady)
		fifo.readyProcessQueue.Mu.Lock()
		fifo.readyProcessQueue.Enqueue(nextProcess)
		fifo.readyProcessQueue.Mu.Unlock()

		fifo.shortTermSchedulerNews <- dto.SchedulerNew{
			PID:          nextProcess.PID,
			ActualStatus: enum.ProcessStatusReady,
			NewStatus:    enum.ProcessStatusExec,
			Receiver:     enum.SubModuleShortTermScheduler,
		}
		fifo.readyProcessQueue.ItemReleased()
		return
	}
	fifo.susReadyProcessQueue.Mu.Unlock()

}

func (fifo *FifoLongTermSchedulerStrategy) FinalizeProcess(PID int) {
	fifo.execProcessQueue.WaitForItems()

	processToTerminate := fifo.execProcessQueue.FindByPID(PID)
	if processToTerminate == nil {
		slog.Info("There is not a process with PID: " + strconv.Itoa(PID) + " in EXEC queue")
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

	_ = fifo.execProcessQueue.Dequeue(processToTerminate)
	fifo.execProcessQueue.Mu.Unlock()
	processToTerminate.ChangeStatus(enum.ProcessStatusExit)

	servicelocator.GetServiceLocator().EnableCpuInstance(PID)

	if !memoryResponse.Success {
		// TODO: Logear respuesta negativa de la memoria para terminar un proceso
		fifo.exitProcessQueue.Enqueue(processToTerminate)
		return
	}

	slog.Info("## PID: " + strconv.Itoa(processToTerminate.PID) + " - Finaliza el proceso")
	shared.Logger().Info("## PID: " + strconv.Itoa(processToTerminate.PID) + " - Finaliza el proceso")
	processToTerminate.LogMetrics()

	fifo.susReadyProcessQueue.WaitForItems()

	nextProcess := fifo.susReadyProcessQueue.Peek()
	if nextProcess == nil {
		// TODO: Loggear no hay procesos en la cola de suspendedReady
		return
	}

	fifo.susReadyProcessQueue.Dequeue(nextProcess)
	fifo.susReadyProcessQueue.Mu.Unlock()

	nextProcess.ChangeStatus(enum.ProcessStatusReady)
	fifo.readyProcessQueue.Mu.Lock()
	fifo.readyProcessQueue.Enqueue(nextProcess)
	fifo.readyProcessQueue.Mu.Unlock()

	fifo.shortTermSchedulerNews <- dto.SchedulerNew{
		PID:          nextProcess.PID,
		ActualStatus: enum.ProcessStatusReady,
		NewStatus:    enum.ProcessStatusExec,
		Receiver:     enum.SubModuleShortTermScheduler,
	}

	fifo.readyProcessQueue.ItemReleased()
}
