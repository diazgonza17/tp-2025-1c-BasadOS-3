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
	nextProcess := fifo.readyProcessQueue.Peek()
	if nextProcess == nil {
		return
	}

	serviceLocator := servicelocator.GetServiceLocator()
	cpuRepository := serviceLocator.ReturnCpuInstance(nextProcess.PID)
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

	if err := cpuRepository.DispatchProcess(context.Background(), dispatchProcessRequest); err != nil {
		slog.Error("Error dispatching PID: "+strconv.Itoa(nextProcess.PID)+" to cpu: "+cpuRepository.GetID(), "error: "+err.Error())
		return
	}

	fifo.readyProcessQueue.Dequeue(nextProcess)
	nextProcess.ChangeStatus(enum.ProcessStatusExec)
	fifo.execProcessQueue.Enqueue(nextProcess)
}

func (fifo *FifoShortTermStrategy) PerformIoRequest(ioRequest *dto.IoRequest) {
	ctx := context.Background()

	processToBlock := fifo.execProcessQueue.FindByPID(ioRequest.PID)
	if processToBlock == nil {
		return
	}

	fifo.execProcessQueue.Dequeue(processToBlock)
	processToBlock.ChangeStatus(enum.ProcessStatusBlocked)
	fifo.blockedProcessQueue.Enqueue(processToBlock)

	shared.Logger().Info("## PID: " + strconv.Itoa(ioRequest.PID) + " - Bloqueado por IO: " + ioRequest.DeviceName)
	servicelocator.GetServiceLocator().EnableCpuInstance(ioRequest.PID)

	ioRepository := servicelocator.GetServiceLocator().ReturnIoInstance(ioRequest.DeviceName)
	if err := ioRepository.RequestIoOperation(ctx, ioRequest.PID, ioRequest.TimeInMilliseconds); err != nil {
		servicelocator.GetServiceLocator().EnqueueIoRequest(ioRequest)
	}
}

func (fifo *FifoShortTermStrategy) UnblockProcess(PID int) {
	processToReady := fifo.blockedProcessQueue.FindByPID(PID)
	if processToReady == nil {
		return
	}

	fifo.blockedProcessQueue.Dequeue(processToReady)
	processToReady.ChangeStatus(enum.ProcessStatusReady)
	fifo.readyProcessQueue.Enqueue(processToReady)
	fifo.newsChannel <- dto.SchedulerNew{
		PID:          processToReady.PID,
		ActualStatus: enum.ProcessStatusReady,
		NewStatus:    enum.ProcessStatusExec,
		Receiver:     enum.SubModuleShortTermScheduler,
	}
}
