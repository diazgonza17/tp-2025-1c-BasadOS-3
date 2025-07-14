package dto

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"strconv"
)

// SchedulerNew struct to manage news between schedulers
type SchedulerNew struct {
	PID                 int
	ActualStatus        enum.ProcessStatus
	NewStatus           enum.ProcessStatus
	Receiver            enum.SubmoduleName
	Producer            enum.SubmoduleName
	IoRequest           *IoRequest
	DumpMemoryRequested bool
}

func (schNew *SchedulerNew) ToString() string {
	return fmt.Sprintf("PID: %s; ActualStatus: %s; NewStatus: %s ; Producer: %s", strconv.Itoa(schNew.PID), schNew.ActualStatus, schNew.NewStatus, schNew.Producer)
}
