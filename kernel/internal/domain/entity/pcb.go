package entity

import (
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"strconv"
	"time"
)

// PCB (Process Control Block) representa la estructura que contiene información sobre un proceso.
// PID identificador único del proceso.
// PC (Program Counter) indica la posición actual de ejecución del proceso.
// ME (Metrica de Estado) almacena un mapa con el estado del proceso y la cantidad de veces en las que estuvo en dicho estado.
// MT (Metrica de Tiempo) almacena un mapa con el estado del proceso y el tiempo transcurrido en dicho estado.
type PCB struct {
	PID                  int
	PC                   int
	ME                   map[enum.ProcessStatus]int
	MT                   map[enum.ProcessStatus]time.Duration
	Status               enum.ProcessStatus
	IoName               string // TODO: Es necesario este campo?
	Size                 int
	InstructionsFileName string
	UpdatedAt            *time.Time
	CreatedAt            time.Time
}

func NewPCB(pid, pc int, status enum.ProcessStatus, size int) *PCB {
	now := time.Now()
	shared.Logger().Info("## PID: " + strconv.Itoa(pid) + " Se crea el proceso - Estado: NEW")
	return &PCB{
		PID:       pid,
		PC:        pc,
		ME:        make(map[enum.ProcessStatus]int),
		MT:        make(map[enum.ProcessStatus]time.Duration),
		Status:    status,
		Size:      size,
		UpdatedAt: &now,
		CreatedAt: now,
	}
}

func (p *PCB) ChangeStatus(newStatus enum.ProcessStatus) {
	now := time.Now()
	shared.Logger().Info("## PID: " + strconv.Itoa(p.PID) + " Pasa del estado " + p.Status.String() + " al estado " + newStatus.String())

	// Modifica el mapa de estado del proceso:
	// 1. En caso de que el proceso haya pasado por dicho estado, aumenta la cantidad en 1
	_, ok := p.ME[newStatus]
	if ok {
		p.ME[newStatus]++
	} else {
		// 2. En caso de que no haya pasado por ese estado lo agrega
		p.ME[newStatus] = 1
	}

	// Modifica el mapa de tiempo por estado:
	dif := now.Sub(*p.UpdatedAt)

	duration, ok := p.MT[newStatus]
	if ok {
		p.MT[newStatus] = (duration + dif) * time.Millisecond
	} else {
		p.MT[newStatus] = dif * time.Millisecond // TODO: Revisar esto
	}

	p.Status = newStatus
	p.UpdatedAt = &now
}

func (p *PCB) LogMetrics() {
	shared.Logger().Info(
		"## PID: "+strconv.Itoa(p.PID)+" - Métricas de estado:",
		"NEW: "+strconv.Itoa(p.ME[enum.ProcessStatusNew])+" Time: "+p.MT[enum.ProcessStatusNew].String(),
		"READY: "+strconv.Itoa(p.ME[enum.ProcessStatusReady])+" Time: "+p.MT[enum.ProcessStatusReady].String(),
		"BLOCKED: "+strconv.Itoa(p.ME[enum.ProcessStatusBlocked])+" Time: "+p.MT[enum.ProcessStatusBlocked].String(),
		"EXEC: "+strconv.Itoa(p.ME[enum.ProcessStatusExec])+" Time: "+p.MT[enum.ProcessStatusExec].String(),
		"SUSPENDED_BLOCKED: "+strconv.Itoa(p.ME[enum.ProcessStatusSuspendedBlocked])+" Time: "+p.MT[enum.ProcessStatusSuspendedBlocked].String(),
		"SUSPENDED_READY: "+strconv.Itoa(p.ME[enum.ProcessStatusReady])+" Time: "+p.MT[enum.ProcessStatusReady].String(),
		"EXIT: "+strconv.Itoa(p.ME[enum.ProcessStatusExit])+" Time: "+p.MT[enum.ProcessStatusExit].String(),
	)
}
