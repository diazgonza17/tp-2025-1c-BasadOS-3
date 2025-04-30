package dto

import "github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"

type SchedulerNew struct {
	PID       int
	StatusNew enum.ProcessStatus
}
