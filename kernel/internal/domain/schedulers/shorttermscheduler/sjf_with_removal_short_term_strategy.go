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
		preemptionCooldown: 500 * time.Millisecond, // Cooldown de 500ms entre desalojos
		mu:                 &sync.RWMutex{},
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
}

func (sjf *SjfWithRemovalShortTermStrategy) SetupStrategy(data *StrategyInitialData) {
	sjf.newsChannel = data.NewsChannel
	sjf.readyProcessQueue = data.ReadyProcessQueue
	sjf.blockedProcessQueue = data.BlockedProcessQueue
	sjf.execProcessQueue = data.ExecProcessQueue
	sjf.interruptConfirmationChannel = data.InterruptConfirmationChan
}

// getCachedEstimation obtiene estimación del cache o la calcula si no existe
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

// invalidateCache invalida el cache de estimaciones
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

	sjf.readyProcessQueue.Mu.Lock()
	defer sjf.readyProcessQueue.Mu.Unlock()

	// Early return si no hay procesos suficientes
	if sjf.readyProcessQueue.Len() == 0 {
		sjf.readyProcessQueue.ItemReleased()
		return
	}

	processInExecution := sjf.execProcessQueue.Peek()
	if processInExecution == nil {
		sjf.readyProcessQueue.ItemReleased()
		return
	}

	// Solo ordenar si es necesario
	if sjf.readyProcessQueue.Len() > 1 && !sjf.queueIsSorted {
		sjf.estimationHelper.SortQueue(sjf.readyProcessQueue)
		sjf.queueIsSorted = true
	}

	bestEstimationProcess := sjf.readyProcessQueue.Peek()
	if bestEstimationProcess == nil {
		sjf.readyProcessQueue.ItemReleased()
		return
	}

	// Usar cache para estimaciones
	bestEst := sjf.getCachedEstimation(bestEstimationProcess)
	currentEst := sjf.getCachedEstimation(processInExecution)

	// Early return si no vale la pena el desalojo
	if bestEst >= currentEst {
		sjf.readyProcessQueue.ItemReleased()
		return
	}

	// Verificar si la diferencia justifica el desalojo (al menos 10% mejor)
	if (currentEst-bestEst)/currentEst < 0.1 {
		sjf.readyProcessQueue.ItemReleased()
		return
	}

	// Proceder con el desalojo
	sjf.performPreemption(processInExecution, bestEstimationProcess)
}

func (sjf *SjfWithRemovalShortTermStrategy) performPreemption(processInExecution, bestEstimationProcess *entity.PCB) {
	interruptRequest := &dto.InterruptRequest{
		PID:              processInExecution.PID,
		InterruptMessage: "best estimated process has come",
	}

	serviceLocator := servicelocator.GetServiceLocator()
	usedCpuInstance := serviceLocator.RetrieveUsedCpuByPid(processInExecution.PID)

	if err := usedCpuInstance.SendInterrupt(interruptRequest); err != nil {
		shared.Logger().ScreenLogger().Error("error interrupting cpu with pid: "+strconv.Itoa(interruptRequest.PID), err.Error())
		sjf.readyProcessQueue.ItemReleased()
		return
	}

	// Actualizar timestamp de último desalojo
	sjf.lastPreemption = time.Now()

	// Crear goroutine para manejar el desalojo de forma asíncrona
	go sjf.handlePreemptionResponse(processInExecution, bestEstimationProcess, usedCpuInstance)

	sjf.readyProcessQueue.ItemReleased()
}

func (sjf *SjfWithRemovalShortTermStrategy) handlePreemptionResponse(processInExecution, bestEstimationProcess *entity.PCB, usedCpuInstance repository.BaseCpuRepository) {
	// Esperar confirmación con timeout
	if !sjf.waitForInterruptConfirmationNonBlocking() {
		return // Timeout o error
	}

	shared.Logger().Info(fmt.Sprintf("## (PID %d) - Desalojado por algoritmo SJF", processInExecution.PID))

	serviceLocator := servicelocator.GetServiceLocator()
	serviceLocator.ReplaceCpuInstance(processInExecution.PID, bestEstimationProcess.PID)

	// Mover proceso a ready de forma thread-safe
	sjf.moveProcessToReady(processInExecution)

	// Despachar nuevo proceso
	if err := sjf.dispatchProcessToCpu(usedCpuInstance, bestEstimationProcess); err != nil {
		shared.Logger().ScreenLogger().Error(fmt.Sprintf("error dispatching process after preemption: %s", err.Error()))
		return
	}

	// Mover proceso a exec de forma thread-safe
	sjf.moveProcessToExec(bestEstimationProcess)
}

func (sjf *SjfWithRemovalShortTermStrategy) moveProcessToReady(process *entity.PCB) {
	sjf.execProcessQueue.Mu.Lock()
	sjf.execProcessQueue.Dequeue(process)
	sjf.execProcessQueue.Mu.Unlock()

	process.ChangeStatus(enum.ProcessStatusReady)

	sjf.readyProcessQueue.Mu.Lock()
	sjf.readyProcessQueue.Enqueue(process)
	sjf.queueIsSorted = false
	sjf.readyProcessQueue.Mu.Unlock()

	// Invalidar cache del proceso movido
	sjf.invalidateCache(process.PID)
	sjf.readyProcessQueue.ItemReleased()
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

func (sjf *SjfWithRemovalShortTermStrategy) waitForInterruptConfirmationNonBlocking() bool {
	timeout := time.NewTimer(5 * time.Second) // Reducido a 5s para mejor responsividad
	defer timeout.Stop()

	select {
	case pidConfirmation := <-sjf.interruptConfirmationChannel:
		shared.Logger().Info(fmt.Sprintf("Confirmacion de PID %d interruptido recibida", pidConfirmation))
		return true
	case <-timeout.C:
		shared.Logger().ScreenLogger().Error("Timeout esperando confirmacion de interrupcion de CPU")
		return false
	}
}

// Método legacy para compatibilidad
func (sjf *SjfWithRemovalShortTermStrategy) WaitForInterruptConfirmation() {
	sjf.waitForInterruptConfirmationNonBlocking()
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
