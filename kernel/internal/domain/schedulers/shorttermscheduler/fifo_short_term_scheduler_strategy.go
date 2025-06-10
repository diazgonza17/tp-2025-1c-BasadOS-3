package shorttermscheduler

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/servicelocator"
	"log/slog"
	"strconv"
)

func FifoShortTermStrategyFactory(newsChannel chan dto.SchedulerNew) *FifoShortTermStrategy {
	return newFifoShortTermStrategy(
		newsChannel,
	)
}

func newFifoShortTermStrategy(newsChannel chan dto.SchedulerNew) *FifoShortTermStrategy {
	return &FifoShortTermStrategy{
		newsChannel: newsChannel,
	}
}

type FifoShortTermStrategy struct {
	newsChannel chan dto.SchedulerNew

	readyProcessQueue   *queue.ProcessQueue
	blockedProcessQueue *queue.ProcessQueue
	execProcessQueue    *queue.ProcessQueue

	blockedProcessByIoQueue map[string]*queue.ProcessQueue
}

func (fifo *FifoShortTermStrategy) SetupStrategy(
	readyProcessQueue *queue.ProcessQueue,
	blockedProcessQueue *queue.ProcessQueue,
	execProcessQueue *queue.ProcessQueue,
	blockedProcessByIoQueue map[string]*queue.ProcessQueue,
) {
	fifo.readyProcessQueue = readyProcessQueue
	fifo.blockedProcessQueue = blockedProcessQueue
	fifo.execProcessQueue = execProcessQueue
	fifo.blockedProcessByIoQueue = blockedProcessByIoQueue
}

// PerformExecProcessOperation It retrieve the next process in ready
// process queue and change its status to "Exec". Then it dispatch
// the PID and the PC to CPU module.
func (fifo *FifoShortTermStrategy) PerformExecProcessOperation() {
	fifo.readyProcessQueue.WaitForItems()

	nextProcess := fifo.readyProcessQueue.Peek()
	if nextProcess == nil {
		fifo.readyProcessQueue.Mu.Unlock()
		return
	}
	fifo.readyProcessQueue.Dequeue(nextProcess)
	fifo.readyProcessQueue.Mu.Unlock()

	serviceLocator := servicelocator.GetServiceLocator()
	cpuRepository := serviceLocator.RetrieveCpuInstance(nextProcess.PID)
	if cpuRepository == nil {
		slog.Debug("There are not cpus available to execute PID: " + strconv.Itoa(nextProcess.PID))
		fifo.newsChannel <- dto.SchedulerNew{
			PID:          nextProcess.PID,
			ActualStatus: nextProcess.Status,
			NewStatus:    enum.ProcessStatusExec,
			Receiver:     enum.SubModuleShortTermScheduler,
		}
		return
	}

	dispatchProcessRequest := &dto.DispatchProcessRequest{
		PID:                  nextProcess.PID,
		PC:                   nextProcess.PC,
		InstructionsFileName: nextProcess.InstructionsFileName,
	}

	if err := cpuRepository.DispatchProcess(dispatchProcessRequest); err != nil {
		slog.Error("Error dispatching PID: "+strconv.Itoa(nextProcess.PID)+" to cpu: "+cpuRepository.GetID(), "error: "+err.Error())
		return
	}

	nextProcess.ChangeStatus(enum.ProcessStatusExec)
	fifo.execProcessQueue.Mu.Lock()
	fifo.execProcessQueue.Enqueue(nextProcess)
	fifo.execProcessQueue.Mu.Unlock()
	fifo.execProcessQueue.ItemReleased()
}

func (fifo *FifoShortTermStrategy) PerformIoRequest(ioRequest *dto.IoRequest) {
	fifo.execProcessQueue.WaitForItems()

	processToBlock := fifo.execProcessQueue.FindByPID(ioRequest.PID)
	if processToBlock == nil {
		fifo.execProcessQueue.Mu.Unlock()
		return
	}
	fifo.execProcessQueue.Dequeue(processToBlock)
	fifo.execProcessQueue.Mu.Unlock()

	processToBlock.ChangeStatus(enum.ProcessStatusBlocked)
	fifo.blockedProcessQueue.Mu.Lock()
	fifo.blockedProcessQueue.Enqueue(processToBlock)
	fifo.blockedProcessQueue.Mu.Unlock()
	go fifo.blockedProcessQueue.ItemReleased()

	shared.Logger().Info("## PID: " + strconv.Itoa(ioRequest.PID) + " - Bloqueado por IO: " + ioRequest.DeviceName)
	servicelocator.GetServiceLocator().EnableCpuInstance(ioRequest.PID)

	ctx := context.Background()
	ioRepository := servicelocator.GetServiceLocator().ReturnIoInstance(ioRequest.DeviceName)
	if ioRepository == nil {
		return
	}
	if err := ioRepository.RequestIoOperation(ctx, ioRequest.PID, ioRequest.TimeInMilliseconds); err != nil {
		servicelocator.GetServiceLocator().EnqueueIoRequest(ioRequest)
	}
}

func (fifo *FifoShortTermStrategy) UnblockProcess(PID int) {
	fifo.blockedProcessQueue.WaitForItems()

	processToReady := fifo.blockedProcessQueue.FindByPID(PID)
	if processToReady == nil {
		fifo.blockedProcessQueue.Mu.Unlock()
		return
	}
	fifo.blockedProcessQueue.Dequeue(processToReady)
	fifo.blockedProcessQueue.Mu.Unlock()

	processToReady.ChangeStatus(enum.ProcessStatusReady)
	fifo.readyProcessQueue.Mu.Lock()
	fifo.readyProcessQueue.Enqueue(processToReady)
	fifo.readyProcessQueue.Mu.Unlock()

	shortTermNew := dto.SchedulerNew{
		PID:          processToReady.PID,
		ActualStatus: enum.ProcessStatusReady,
		NewStatus:    enum.ProcessStatusExec,
		Receiver:     enum.SubModuleShortTermScheduler,
	}
	go func() {
		fifo.newsChannel <- shortTermNew
	}()
	go fifo.readyProcessQueue.ItemReleased()
}
