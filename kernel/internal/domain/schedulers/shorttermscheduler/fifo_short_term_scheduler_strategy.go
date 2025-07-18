package shorttermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/servicelocator"
	"strconv"
)

func FifoShortTermStrategyFactory() *FifoShortTermStrategy {
	return newFifoShortTermStrategy()
}

func newFifoShortTermStrategy() *FifoShortTermStrategy {
	return &FifoShortTermStrategy{}
}

type FifoShortTermStrategy struct {
	newsChannel chan dto.SchedulerNew

	readyProcessQueue   *queue.ProcessQueue
	blockedProcessQueue *queue.ProcessQueue
	execProcessQueue    *queue.ProcessQueue

	blockedProcessByIoQueue map[string]*queue.ProcessQueue
}

func (fifo *FifoShortTermStrategy) SetupStrategy(data *StrategyInitialData) {
	fifo.newsChannel = data.NewsChannel
	fifo.readyProcessQueue = data.ReadyProcessQueue
	fifo.blockedProcessQueue = data.BlockedProcessQueue
	fifo.execProcessQueue = data.ExecProcessQueue
	fifo.blockedProcessByIoQueue = data.BlockedProcessByIoQueue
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

	serviceLocator := servicelocator.GetServiceLocator()
	cpuRepository := serviceLocator.RetrieveCpuInstance(nextProcess.PID)
	if cpuRepository == nil {
		shared.Logger().ScreenLogger().Debug("There are not cpus available to execute PID: " + strconv.Itoa(nextProcess.PID))
		fifo.readyProcessQueue.Mu.Unlock()
		fifo.readyProcessQueue.ItemReleased()
		fifo.newsChannel <- dto.SchedulerNew{
			PID:          nextProcess.PID,
			ActualStatus: enum.ProcessStatusReady,
			NewStatus:    enum.ProcessStatusExec,
		}
		return
	}

	dispatchProcessRequest := &dto.DispatchProcessRequest{
		PID:                  nextProcess.PID,
		PC:                   nextProcess.PC,
		InstructionsFileName: nextProcess.InstructionsFileName,
	}
	if err := cpuRepository.DispatchProcess(dispatchProcessRequest); err != nil {
		shared.Logger().ScreenLogger().Debug("error dispatching PID: "+strconv.Itoa(nextProcess.PID)+" to cpu: "+cpuRepository.GetID(), "error: "+err.Error())
		fifo.readyProcessQueue.Mu.Unlock()
		fifo.readyProcessQueue.ItemReleased()
		fifo.newsChannel <- dto.SchedulerNew{
			PID:          nextProcess.PID,
			ActualStatus: enum.ProcessStatusReady,
			NewStatus:    enum.ProcessStatusExec,
		}
		return
	}

	fifo.readyProcessQueue.Dequeue(nextProcess)
	fifo.readyProcessQueue.Mu.Unlock()

	nextProcess.ChangeStatus(enum.ProcessStatusExec)
	fifo.execProcessQueue.Mu.Lock()
	fifo.execProcessQueue.Enqueue(nextProcess)
	fifo.execProcessQueue.Mu.Unlock()
	fifo.execProcessQueue.ItemReleased()
}
