package entity

import (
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
	shared.Logger().Info("## PID: " + strconv.Itoa(pid) + " Se crea el proceso - Estado: NEW")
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
			LastEstDuration:  0,
		},
		UpdatedAt: &now,
		CreatedAt: now,
	}
}

func (p *PCB) ChangeStatus(newStatus enum.ProcessStatus) {
	now := time.Now()
	shared.Logger().Info("## PID: " + strconv.Itoa(p.PID) + " Pasa del estado " + p.Status.String() + " al estado " + newStatus.String())

	// Calcular tiempo transcurrido en el estado ACTUAL
	timeInCurrentState := now.Sub(*p.UpdatedAt)

	// Acumular tiempo en el estado ACTUAL (no en el nuevo)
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
	shared.Logger().Info(
		"## PID: "+strconv.Itoa(p.PID)+" - Métricas de estado:",
		"--- NEW: "+strconv.Itoa(p.ME[enum.ProcessStatusNew])+" Time: "+p.timeStatusInSeconds(enum.ProcessStatusNew)+"s ---",
		"--- READY: "+strconv.Itoa(p.ME[enum.ProcessStatusReady])+" Time: "+p.timeStatusInSeconds(enum.ProcessStatusReady)+"s ---",
		"--- BLOCKED: "+strconv.Itoa(p.ME[enum.ProcessStatusBlocked])+" Time: "+p.timeStatusInSeconds(enum.ProcessStatusBlocked)+"s ---",
		"--- EXEC: "+strconv.Itoa(p.ME[enum.ProcessStatusExec])+" Time: "+p.timeStatusInSeconds(enum.ProcessStatusExec)+"s ---",
		"--- SUSPENDED_BLOCKED: "+strconv.Itoa(p.ME[enum.ProcessStatusSuspendedBlocked])+" Time: "+p.timeStatusInSeconds(enum.ProcessStatusSuspendedBlocked)+"s ---",
		"--- SUSPENDED_READY: "+strconv.Itoa(p.ME[enum.ProcessStatusSuspendedReady])+" Time: "+p.timeStatusInSeconds(enum.ProcessStatusSuspendedReady)+"s ---",
		"--- EXIT: "+strconv.Itoa(p.ME[enum.ProcessStatusExit])+" Time: "+p.timeStatusInSeconds(enum.ProcessStatusExit)+"s ---",
	)
}

func (p *PCB) timeStatusInSeconds(status enum.ProcessStatus) string {
	seconds := p.MT[status].Seconds()
	return strconv.FormatFloat(seconds, 'f', 3, 64) // Formatea con 3 decimales
}
