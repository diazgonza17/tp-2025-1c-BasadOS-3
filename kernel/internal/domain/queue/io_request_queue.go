package queue

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"sync"
)

type IoRequestQueue struct {
	items []*dto.IoRequest
	mu    sync.Mutex
}
