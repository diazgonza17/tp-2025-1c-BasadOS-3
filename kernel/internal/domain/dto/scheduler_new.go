package dto

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"strconv"
)

type SchedulerNew struct {
	PID          int
	ShutDown     bool
	ActualStatus enum.ProcessStatus
	NewStatus    enum.ProcessStatus
	Receiver     enum.SubmoduleName
	Producer     enum.SubmoduleName
	IoRequest    *IoRequest
}

func (schNew *SchedulerNew) ToString() string {
	return fmt.Sprintf("PID: %s; ShutDown: %t; ActualStatus: %s; NewStatus: %s ; Producer: %s", strconv.Itoa(schNew.PID), schNew.ShutDown, schNew.ActualStatus, schNew.NewStatus, schNew.Producer)
}
