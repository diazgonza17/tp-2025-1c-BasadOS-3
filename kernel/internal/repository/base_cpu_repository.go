package repository

import (
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
)

type BaseCpuRepository interface {
	GetID() string
	DispatchProcess(dispatchRequest *dto.DispatchProcessRequest) errorhandler.ApiError
	SendInterrupt(interruptRequest *dto.InterruptRequest) errorhandler.ApiError
	NotifySuspendProcess(request *dto.SuspendedProcessNotification) errorhandler.ApiError
}
