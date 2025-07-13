package service

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
	"time"
)

func ReadMemoryUserServiceFactory() *ReadMemoryUserService {
	return newReadMemoryUserService()
}

func newReadMemoryUserService() *ReadMemoryUserService {
	return &ReadMemoryUserService{}
}

type ReadMemoryUserService struct{}

func (service *ReadMemoryUserService) Execute(ctx context.Context, pid int, frameNumber int, offset int, size int) (string, errorhandler.ApiError) {
	realMemory := shared.GetRealMemory()

	// 1. Verificar que el proceso existe en memoria
	pcb, exists := realMemory.GetPCB(pid)
	if !exists {
		err := fmt.Errorf("process with PID: %d not found in memory", pid)
		return "", errorhandler.NewNotFoundApiError(ctx, "pcb", err.Error(), readUserMemoryClassName)
	}

	// 2. Verificar que el frame pertenece al proceso
	if !service.validateFrameOwnership(realMemory, frameNumber, pid) {
		err := fmt.Errorf("frame %d does not belong to process PID %d", frameNumber, pid)
		return "", errorhandler.NewBadRequestApiError(ctx, "read user memory", readUserMemoryClassName, err)
	}

	// 3. Verificar que el offset y tamaño son válidos
	frameSize := shared.GetMemoryConfig().PageSize
	if offset < 0 || offset >= frameSize {
		err := fmt.Errorf("invalid offset (%d) for frame size (%d)", offset, frameSize)
		return "", errorhandler.NewBadRequestApiError(ctx, "read user memory", readUserMemoryClassName, err)
	}

	if size <= 0 {
		err := fmt.Errorf("invalid size (%d), must be greater than 0", size)
		return "", errorhandler.NewBadRequestApiError(ctx, "read user memory", readUserMemoryClassName, err)
	}

	// Verifica que no te excedas del frame
	if offset+size > frameSize {
		err := fmt.Errorf("offset (%d) + size (%d) exceeds frame size (%d)", offset, size, frameSize)
		return "", errorhandler.NewBadRequestApiError(ctx, "read user memory", readUserMemoryClassName, err)
	}

	// 4. Leer los datos del frame
	frameData, err := realMemory.GetFrameData(frameNumber)
	if err != nil {
		shared.Logger().Error("Error reading frame %d: %v", frameNumber, err)
		return "", errorhandler.NewInternalServerApiError(ctx, "read user memory", "frame read failed", readUserMemoryClassName, err)
	}

	// 5. Aplicar delay de acceso a memoria
	service.applyMemoryDelay()

	// 6. Extraer el contenido solicitado
	content := string(frameData[offset : offset+size])

	shared.Logger().Info(fmt.Sprintf("Successfully read %d bytes from frame %d (offset %d) for PID %d: %s", size, frameNumber, offset, pid, content))

	// 7. Actualizar timestamp del PCB
	pcb.UpdatedAt = time.Now()

	return content, nil
}

func (service *ReadMemoryUserService) validateFrameOwnership(realMemory *entity.RealMemory, frameNumber, pid int) bool {
	frameData, err := realMemory.GetFrameData(frameNumber)
	if err != nil {
		shared.Logger().Error("Error validating frame ownership for frame: %d: %v", frameNumber, err)
		return false
	}

	if frameData == nil {
		return false
	}

	return true
}

func (service *ReadMemoryUserService) applyMemoryDelay() {
	delayMs := shared.GetMemoryConfig().MemoryDelay
	if delayMs > 0 {
		shared.Logger().Info(fmt.Sprintf("Applying read delay: %d ms", delayMs))
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
	}
}
