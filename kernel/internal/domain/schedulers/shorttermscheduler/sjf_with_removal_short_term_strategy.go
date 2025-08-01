package shorttermscheduler

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/helpers"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/servicelocator"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
)

func SjfWithRemovalShortTermStrategyFactory() *SjfWithRemovalShortTermStrategy {
	alfa, err := strconv.ParseFloat(shared.GetKernelConfig().Alpha, 64)
	if err != nil {
		shared.Logger().ScreenLogger().Error("Invalid alpha value in config: " + shared.GetKernelConfig().Alpha)
		return nil
	}
	estimationHelper := helpers.NewEstimationHelper(alfa)
	return newSjfWithRemovalShortTermStrategy(estimationHelper)
}

func newSjfWithRemovalShortTermStrategy(estimationHelper *helpers.EstimationHelper) *SjfWithRemovalShortTermStrategy {
	return &SjfWithRemovalShortTermStrategy{
		estimationHelper:   estimationHelper,
		queueIsSorted:      false,
		estimationCache:    make(map[int]float64),
		lastPreemption:     time.Time{},
		preemptionCooldown: defaultCooldownDuration,
		mu:                 &sync.RWMutex{},
		interruptMu:        &sync.Mutex{},
	}
}

type SjfWithRemovalShortTermStrategy struct {
	estimationHelper *helpers.EstimationHelper

	newsChannel                  chan dto.SchedulerNew
	interruptConfirmationChannel chan int

	readyProcessQueue   *queue.ProcessQueue
	blockedProcessQueue *queue.ProcessQueue
	execProcessQueue    *queue.ProcessQueue

	blockedProcessByIoQueue map[string]*queue.ProcessQueue

	// Optimizaciones máximas
	queueIsSorted      bool
	estimationCache    map[int]float64 // Cache de estimaciones
	lastPreemption     time.Time       // Timestamp del último desalojo
	preemptionCooldown time.Duration   // Cooldown entre desalojos
	mu                 *sync.RWMutex   // Mutex para cache
	interruptMu        *sync.Mutex     // Mutex para operaciones de interrupción atómicas
}

func (sjf *SjfWithRemovalShortTermStrategy) SetupStrategy(data *StrategyInitialData) {
	sjf.newsChannel = data.NewsChannel
	sjf.readyProcessQueue = data.ReadyProcessQueue
	sjf.blockedProcessQueue = data.BlockedProcessQueue
	sjf.execProcessQueue = data.ExecProcessQueue
	sjf.interruptConfirmationChannel = data.InterruptConfirmationChan
}

// getCachedEstimation Gets estimation from cache. If it doesn't exist, it will be calculated
func (sjf *SjfWithRemovalShortTermStrategy) getCachedEstimation(pcb *entity.PCB) float64 {
	sjf.mu.RLock()
	if cached, exists := sjf.estimationCache[pcb.PID]; exists {
		sjf.mu.RUnlock()
		return cached
	}
	sjf.mu.RUnlock()

	// Calcular nueva estimación
	estimation := sjf.estimationHelper.BuildPcbEstimation(pcb)

	sjf.mu.Lock()
	sjf.estimationCache[pcb.PID] = estimation
	sjf.mu.Unlock()

	return estimation
}

// invalidateCache Clears estimation caches
func (sjf *SjfWithRemovalShortTermStrategy) invalidateCache(pid int) {
	sjf.mu.Lock()
	delete(sjf.estimationCache, pid)
	sjf.mu.Unlock()
}

func (sjf *SjfWithRemovalShortTermStrategy) PerformExecProcessOperation() {
	// Early return si estamos en cooldown
	if time.Since(sjf.lastPreemption) < sjf.preemptionCooldown {
		return
	}

	// Early return si no hay procesos suficientes
	if sjf.readyProcessQueue.Len() == 0 {
		return
	}

	processInExecution := sjf.execProcessQueue.Peek()
	if processInExecution == nil {
		return
	}

	// Solo ordenar si es necesario
	if sjf.readyProcessQueue.Len() > 1 && !sjf.queueIsSorted {
		sjf.estimationHelper.SortQueue(sjf.readyProcessQueue)
		sjf.queueIsSorted = true
	}

	bestEstimationProcess := sjf.readyProcessQueue.Peek()
	if bestEstimationProcess == nil {
		return
	}

	// Usar cache para estimaciones
	bestEst := sjf.getCachedEstimation(bestEstimationProcess)
	currentEst := sjf.getCachedEstimation(processInExecution)

	// Early return si no vale la pena el desalojo
	if bestEst >= currentEst {
		return
	}

	// Verificar si la diferencia justifica el desalojo
	if (currentEst-bestEst)/currentEst < interruptionThreshold {
		return
	}

	// Proceder con el desalojo
	sjf.performInterruption(processInExecution, bestEstimationProcess)
}

func (sjf *SjfWithRemovalShortTermStrategy) performInterruption(processInExecution, bestEstimationProcess *entity.PCB) {
	interruptRequest := &dto.InterruptRequest{
		PID:              processInExecution.PID,
		InterruptMessage: "best estimated process has come",
	}

	// Bloque atómico para operaciones de interrupción
	//sjf.interruptMu.Lock()

	serviceLocator := servicelocator.GetServiceLocator()
	usedCpuInstance := serviceLocator.RetrieveUsedCpuByPid(processInExecution.PID)

	go func() {
		serviceLocator.EnableCpuInstance(processInExecution.PID)
		// Mover proceso a ready de forma thread-safe
		sjf.moveProcessToReady(processInExecution)
		if err := usedCpuInstance.SendInterrupt(interruptRequest); err != nil {
			shared.Logger().ScreenLogger().Error("error interrupting cpu with pid: "+strconv.Itoa(interruptRequest.PID), err.Error())
			sjf.interruptMu.Unlock()
			sjf.readyProcessQueue.ItemReleased()
			return
		}
	}()

	// Actualizar timestamp de último desalojo
	sjf.lastPreemption = time.Now()
	//sjf.interruptMu.Unlock()

	sjf.handleInterruptionResponse(processInExecution, bestEstimationProcess, usedCpuInstance)

	sjf.readyProcessQueue.ItemReleased()
}

func (sjf *SjfWithRemovalShortTermStrategy) handleInterruptionResponse(processInExecution, bestEstimationProcess *entity.PCB, usedCpuInstance repository.BaseCpuRepository) {
	// Esperar confirmación con timeout
	if !sjf.waitForInterruptConfirmation(processInExecution.PID) {
		return // Timeout o error
	}

	// Mover proceso a ready de forma thread-safe
	sjf.moveProcessToReady(processInExecution)

	shared.Logger().Info(fmt.Sprintf("## (PID: %d) - Desalojado por algoritmo SJF", processInExecution.PID))

	//serviceLocator.ReplaceCpuInstance(processInExecution.PID, bestEstimationProcess.PID)
	//serviceLocator.EnableCpuInstance(processInExecution.PID)

	// Despachar nuevo proceso
	//if err := sjf.dispatchProcessToCpu(usedCpuInstance, bestEstimationProcess); err != nil {
	//	shared.Logger().Error(fmt.Sprintf("Error despachando proceso - (PID %d): %s", bestEstimationProcess.PID, err.Error()))
	//	return
	//}

	// Mover proceso a exec de forma thread-safe
	//sjf.moveProcessToExec(bestEstimationProcess)
}

func (sjf *SjfWithRemovalShortTermStrategy) moveProcessToReady(process *entity.PCB) {
	shared.Logger().Info(fmt.Sprintf("--> (PID: %d) - Moviendose a READY por desalojo", process.PID))

	sjf.execProcessQueue.Mu.Lock()
	sjf.execProcessQueue.Dequeue(process)
	sjf.execProcessQueue.Mu.Unlock()

	process.ChangeStatus(enum.ProcessStatusReady)

	sjf.readyProcessQueue.Enqueue(process)
	sjf.queueIsSorted = false

	sjf.invalidateCache(process.PID)

	shared.Logger().Info(fmt.Sprintf("--> (PID: %d) - Movido a READY", process.PID))
}

func (sjf *SjfWithRemovalShortTermStrategy) moveProcessToExec(process *entity.PCB) {
	sjf.readyProcessQueue.Mu.Lock()
	sjf.readyProcessQueue.Dequeue(process)
	sjf.queueIsSorted = false
	sjf.readyProcessQueue.Mu.Unlock()

	process.ChangeStatus(enum.ProcessStatusExec)

	sjf.execProcessQueue.Mu.Lock()
	sjf.execProcessQueue.Enqueue(process)
	sjf.execProcessQueue.Mu.Unlock()

	// Invalidar cache del proceso movido
	sjf.invalidateCache(process.PID)
	sjf.execProcessQueue.ItemReleased()
}

func (sjf *SjfWithRemovalShortTermStrategy) waitForInterruptConfirmation(PID int) bool {
	timeout := time.NewTimer(defaultInterruptConfirmationTimeOut)
	defer timeout.Stop()

	select {
	case pidConfirmation := <-sjf.interruptConfirmationChannel:
		shared.Logger().Info(fmt.Sprintf("confirmacion de PID %d interrumptido recibida", pidConfirmation))
		return true
	case <-timeout.C:
		shared.Logger().Error(fmt.Sprintf("timeout esperando confirmacion de interrupcion de CPU - PID: %d", PID))
		return false
	}
}

func (sjf *SjfWithRemovalShortTermStrategy) dispatchProcessToCpu(cpuInstance repository.BaseCpuRepository, pcb *entity.PCB) error {
	dispatchRequest := &dto.DispatchProcessRequest{
		PID:                  pcb.PID,
		PC:                   pcb.PC,
		InstructionsFileName: pcb.InstructionsFileName,
	}

	if err := cpuInstance.DispatchProcess(dispatchRequest); err != nil {
		shared.Logger().Error("failed to dispatch process with PID: ", pcb.PID)
		return err
	}
	return nil
}

// RetrieveNextProcessToExecute optimizado con cache
func (sjf *SjfWithRemovalShortTermStrategy) RetrieveNextProcessToExecute() *entity.PCB {
	sjf.readyProcessQueue.Mu.Lock()
	defer sjf.readyProcessQueue.Mu.Unlock()

	if sjf.readyProcessQueue.Len() == 0 {
		return nil
	}

	// Solo ordenar si es necesario
	if !sjf.queueIsSorted && sjf.readyProcessQueue.Len() > 1 {
		sjf.estimationHelper.SortQueue(sjf.readyProcessQueue)
		sjf.queueIsSorted = true
	}

	return sjf.readyProcessQueue.Peek()
}
