package dto

import "github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"

type SchedulerNew struct {
	PID       int
	ShutDown  bool
	NewStatus enum.ProcessStatus
	Receiver  enum.SubmoduleName
	Producer  enum.SubmoduleName
	IoRequest *IoRequest
}

type IoRequest struct {
	DeviceName         string
	TimeInMilliseconds int
}
