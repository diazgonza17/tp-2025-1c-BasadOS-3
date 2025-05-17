package shorttermscheduler

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/servicelocator"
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

// PlanningQueue No implementation for fifo strategy
func (fifo *FifoShortTermStrategy) PlanningQueue() {}

// PerformExecProcessOperation It retrieve the next process in ready
// process queue and change its status to "Exec". Then it dispatch
// the PID and the PC to CPU module.
func (fifo *FifoShortTermStrategy) PerformExecProcessOperation() {
	nextProcess := fifo.readyProcessQueue.Peek()
	if nextProcess == nil {
		return
	}

	fifo.readyProcessQueue.Dequeue(nextProcess)
	nextProcess.ChangeStatus(enum.ProcessStatusExec)
	fifo.execProcessQueue.Enqueue(nextProcess)

	serviceLocator := servicelocator.GetServiceLocator()
	cpuIndex, cpuRepository := serviceLocator.ReturnCpuInstance()
	defer serviceLocator.EnableCpuInstance(cpuIndex)

	dispatchProcessRequest := &dto.DispatchProcessRequest{
		PID: nextProcess.PID,
		PC:  nextProcess.PC,
	}
	err := cpuRepository.DispatchProcess(context.Background(), dispatchProcessRequest)
	if err != nil {
		// TODO: Loggear error al despachar proceso a cpu
		return
	}
}

func (fifo *FifoShortTermStrategy) PerformIoRequest(ioRequest *dto.IoRequest) {
	processToBlock := fifo.execProcessQueue.FindByPID(ioRequest.PID)
	if processToBlock == nil {
		return
	}

	fifo.execProcessQueue.Dequeue(processToBlock)
	processToBlock.ChangeStatus(enum.ProcessStatusBlocked)
	fifo.blockedProcessQueue.Enqueue(processToBlock)

	ioRepository := servicelocator.GetServiceLocator().ReturnIoInstance(ioRequest.DeviceName)
	err := ioRepository.RequestIoOperation(ioRequest.PID, ioRequest.TimeInMilliseconds)
	if err != nil {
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
