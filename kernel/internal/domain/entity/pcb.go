package entity

import (
	"fmt"
	"strconv"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
)

// PCB (Process Control Block) representa la estructura que contiene información sobre un proceso.
// PID identificador único del proceso.
// PC (Program Counter) indica la posición actual de ejecución del proceso.
// ME (Metrica de Estado) almacena un mapa con el estado del proceso y la cantidad de veces en las que estuvo en dicho estado.
// MT (Metrica de Tiempo) almacena un mapa con el estado del proceso y el tiempo transcurrido en dicho estado.
type PCB struct {
	PID                  int
	PC                   int
	Size                 int
	InstructionsFileName string
	Status               enum.ProcessStatus
	ME                   map[enum.ProcessStatus]int
	MT                   map[enum.ProcessStatus]time.Duration
	LastExecutionDetails *LastExecutionDetails
	UpdatedAt            *time.Time
	CreatedAt            time.Time
}

func NewPCB(pid, pc int, status enum.ProcessStatus, size int) *PCB {
	now := time.Now()
	shared.Logger().Info(fmt.Sprintf("## (PID: %d) Se crea el proceso - Estado: NEW", pid))
	me := map[enum.ProcessStatus]int{
		enum.ProcessStatusNew: 1,
	}
	mt := map[enum.ProcessStatus]time.Duration{
		enum.ProcessStatusNew: 0, // Inicializar en 0, no en 1 segundo
	}
	return &PCB{
		PID:    pid,
		PC:     pc,
		ME:     me,
		MT:     mt,
		Status: status,
		Size:   size,
		LastExecutionDetails: &LastExecutionDetails{
			LastExecDuration: 0,
			LastEstDuration:  float64(shared.GetKernelConfig().SuspensionTime),
		},
		UpdatedAt: &now,
		CreatedAt: now,
	}
}

func (p *PCB) ChangeStatus(newStatus enum.ProcessStatus) {
	now := time.Now()
	shared.Logger().Info(fmt.Sprintf("## PID: " + strconv.Itoa(p.PID) + " Pasa del estado " + p.Status.String() + " al estado " + newStatus.String()))

	// Calcular tiempo transcurrido en el estado ACTUAL
	timeInCurrentState := now.Sub(*p.UpdatedAt)

	// Acumular tiempo en el estado actual
	if _, exists := p.MT[p.Status]; exists {
		p.MT[p.Status] += timeInCurrentState
	} else {
		p.MT[p.Status] = timeInCurrentState
	}

	// Si está saliendo del estado EXEC, guardar duración de ejecución
	if p.Status == enum.ProcessStatusExec {
		p.LastExecutionDetails.LastExecDuration = float64(timeInCurrentState.Milliseconds())
	}

	// Actualizar contador de estados para el NUEVO estado
	if _, ok := p.ME[newStatus]; ok {
		p.ME[newStatus]++
	} else {
		p.ME[newStatus] = 1
		// Inicializar tiempo para el nuevo estado si no existe
		p.MT[newStatus] = 0
	}

	p.Status = newStatus
	p.UpdatedAt = &now
}

func (p *PCB) LogMetrics() {
	if p.Status == enum.ProcessStatusExit {
		now := time.Now()
		p.MT[enum.ProcessStatusExit] = now.Sub(*p.UpdatedAt)
	}

	shared.Logger().Info(
		"## PID: "+strconv.Itoa(p.PID)+" - Métricas de estado:",
		"--- NEW: "+strconv.Itoa(p.ME[enum.ProcessStatusNew])+" Time: "+p.timeStatusInMilliseconds(enum.ProcessStatusNew)+"ms ---",
		"--- READY: "+strconv.Itoa(p.ME[enum.ProcessStatusReady])+" Time: "+p.timeStatusInMilliseconds(enum.ProcessStatusReady)+"ms ---",
		"--- BLOCKED: "+strconv.Itoa(p.ME[enum.ProcessStatusBlocked])+" Time: "+p.timeStatusInMilliseconds(enum.ProcessStatusBlocked)+"ms ---",
		"--- EXEC: "+strconv.Itoa(p.ME[enum.ProcessStatusExec])+" Time: "+p.timeStatusInMilliseconds(enum.ProcessStatusExec)+"ms ---",
		"--- SUSPENDED_BLOCKED: "+strconv.Itoa(p.ME[enum.ProcessStatusSuspendedBlocked])+" Time: "+p.timeStatusInMilliseconds(enum.ProcessStatusSuspendedBlocked)+"ms ---",
		"--- SUSPENDED_READY: "+strconv.Itoa(p.ME[enum.ProcessStatusSuspendedReady])+" Time: "+p.timeStatusInMilliseconds(enum.ProcessStatusSuspendedReady)+"ms ---",
		"--- EXIT: "+strconv.Itoa(p.ME[enum.ProcessStatusExit])+" Time: "+p.timeStatusInMilliseconds(enum.ProcessStatusExit)+"ms ---",
	)
}

func (p *PCB) timeStatusInMilliseconds(status enum.ProcessStatus) string {
	milliseconds := p.MT[status].Milliseconds()
	return fmt.Sprintf("%d", milliseconds) // Formatea con 3 decimales
}
