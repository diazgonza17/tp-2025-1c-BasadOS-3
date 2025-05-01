package repository

import (
	"context"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
)

type BaseMemoryRepository interface {
	PingMemory(ctx context.Context) (*httpmessages.PingMessage, errorhandler.ApiError)
}
