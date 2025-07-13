package service

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
	"time"
)

func WriteMemoryUserServiceFactory() *WriteMemoryUserService {
	return newWriteMemoryUserService()
}

func newWriteMemoryUserService() *WriteMemoryUserService {
	return &WriteMemoryUserService{}
}

type WriteMemoryUserService struct{}

func (service *WriteMemoryUserService) Execute(ctx context.Context, pid int, frameNumber int, offset int, content string) (bool, errorhandler.ApiError) {
	realMemory := shared.GetRealMemory()

	pcb, exists := realMemory.GetPCB(pid)
	if !exists {
		err := fmt.Errorf("process with PID: %d not found in memory", pid)
		return false, errorhandler.NewNotFoundApiError(ctx, "pcb", err.Error(), writeUserMemoryClassName)
	}

	if !service.validateFramOwnership(realMemory, frameNumber, pid) {
		err := fmt.Errorf("frame %d does not belong to process PID %d", frameNumber, pid)
		return false, errorhandler.NewBadRequestApiError(ctx, "write user memory", writeUserMemoryClassName, err)
	}

	contentBytes := []byte(content)
	frameSize := shared.GetMemoryConfig().PageSize

	if offset+len(contentBytes) > frameSize {
		err := fmt.Errorf("content size (%d) + offset (%d) exceeds frame size (%d)", len(contentBytes), offset, frameSize)
		return false, errorhandler.NewBadRequestApiError(ctx, "write user memory", writeUserMemoryClassName, err)
	}

	currentFrameData, err := realMemory.GetFrameData(frameNumber)
	if err != nil {
		shared.Logger().Error("Error reading frame %d: %v", frameNumber, err)
		return false, errorhandler.NewInternalServerApiError(ctx, "write user memory", "frame read failed", writeUserMemoryClassName, err)
	}

	service.applyMemoryDelay()

	copy(currentFrameData[offset:], contentBytes)

	err = realMemory.WriteFrameData(frameNumber, currentFrameData)
	if err != nil {
		shared.Logger().Error(fmt.Sprintf("Error writing frame %d: %v", frameNumber, err))
		return false, errorhandler.NewInternalServerApiError(ctx, "write user memory", "frame write failed", writeUserMemoryClassName, err)
	}

	shared.Logger().Info(fmt.Sprintf("SuccessFully wrote frame %d bytes to frame %d (offset %d) for PID %d: %s", len(contentBytes), frameNumber, offset, frameNumber, content))

	pcb.UpdatedAt = time.Now()

	return true, nil
}

func (service *WriteMemoryUserService) validateFramOwnership(realMemory *entity.RealMemory, frameNumber, pid int) bool {
	frameData, err := realMemory.GetFrameData(frameNumber)
	if err != nil {
		shared.Logger().Error("Error validating frame ownership for frame: %d,:%w", frameNumber, err)
		return false
	}

	if frameData == nil {
		return false
	}

	return true
}

func (service *WriteMemoryUserService) applyMemoryDelay() {
	delayMs := shared.GetMemoryConfig().MemoryDelay
	if delayMs > 0 {
		shared.Logger().Info(fmt.Sprintf("Applying write delay: %d ms", delayMs))
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
	}

}
