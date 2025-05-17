package repository

import "github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"

type BaseIoRepository interface {
	RequestIoOperation(PID, time int) errorhandler.ApiError
}
