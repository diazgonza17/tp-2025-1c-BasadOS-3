package entity

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"time"
)

// PCB (Process Control Block) representa la estructura que contiene información sobre un proceso.
// PID identificador único del proceso.
// PC (Program Counter) indica la posición actual de ejecución del proceso.
// ME (Metrica de Estado) almacena un mapa con el estado del proceso y la cantidad de veces en las que estuvo en dicho estado.
// MT (Metrica de Tiempo) almacena un mapa con el estado del proceso y el tiempo transcurrido en dicho estado.
type PCB struct {
	PID    int
	PC     int
	ME     map[enum.ProcessStatus]int
	MT     map[enum.ProcessStatus]time.Duration
	Status enum.ProcessStatus
	IoName string
}
