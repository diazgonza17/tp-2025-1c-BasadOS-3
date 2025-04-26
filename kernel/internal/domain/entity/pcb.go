package entity

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"time"
)

type PCB struct {
	PID int
	PC  int
	ME  map[enum.ProcessStatus]int
	MT  map[enum.ProcessStatus]time.Duration
}
