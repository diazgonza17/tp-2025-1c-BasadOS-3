package dto

import "github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"

type SchedulerNew struct {
	PID          int
	ShutDown     bool
	ActualStatus enum.ProcessStatus
	NewStatus    enum.ProcessStatus
	Receiver     enum.SubmoduleName
	Producer     enum.SubmoduleName
	IoRequest    *IoRequest
}
