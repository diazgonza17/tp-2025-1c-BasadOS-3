package dto

import "github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"

type SchedulerTask struct {
	PID          int                `json:"pid"`
	ActualStatus enum.ProcessStatus `json:"actual_status"`
	NewStatus    enum.ProcessStatus `json:"new_status"`
	*IoRequest
	DumpMemoryRequested bool `json:"dump_memory_requested"`
}
