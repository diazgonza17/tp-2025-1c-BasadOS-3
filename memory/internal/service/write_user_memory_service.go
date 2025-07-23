package service

import (
	"context"
	"fmt"
	"time"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
)

// Estructura auxiliar para la validación de frames
type frameInfo struct {
	Path  []int
	Frame int
}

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
		shared.Logger().Error(fmt.Sprintf("Error reading frame %d: %v", frameNumber, err))
		return false, errorhandler.NewInternalServerApiError(ctx, "write user memory", "frame read failed", writeUserMemoryClassName, err)
	}

	service.applyMemoryDelay()

	copy(currentFrameData[offset:], contentBytes)

	err = realMemory.WriteFrameData(frameNumber, currentFrameData)
	if err != nil {
		shared.Logger().Error(fmt.Sprintf("Error writing frame %d: %v", frameNumber, err))
		return false, errorhandler.NewInternalServerApiError(ctx, "write user memory", "frame write failed", writeUserMemoryClassName, err)
	}

	if pcb.Metrics != nil {
		pcb.Metrics.IncrementMemoryWrites()
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("PID %d - Incrementado MemoryWrites (total: %d)", pid, pcb.Metrics.MemoryWrites()))
	}

	physicalAddress := frameNumber*shared.GetMemoryConfig().PageSize + offset
	shared.Logger().Info(fmt.Sprintf("## PID: %d - Escritura - Dir. Física: %d - Tamaño: %d", pid, physicalAddress, len(contentBytes)))

	pcb.UpdatedAt = time.Now()

	return true, nil
}

func (service *WriteMemoryUserService) validateFramOwnership(realMemory *entity.RealMemory, frameNumber, pid int) bool {
	pcb, exists := realMemory.GetPCB(pid)
	if !exists {
		shared.Logger().Error(fmt.Sprintf("PCB not found for PID %d during frame ownership validation", pid))
		return false
	}

	if pcb.PageTable == nil {
		shared.Logger().Error(fmt.Sprintf("Page table not found for PID %d during frame ownership validation", pid))
		return false
	}

	// Buscar todas las páginas presentes del proceso usando BFS
	presentPages := service.findPresentPages(pcb.PageTable, []int{}, shared.GetMemoryConfig().NumberOfLevels)

	// Verificar si el frame pertenece a alguna página presente del proceso
	for _, pageInfo := range presentPages {
		if pageInfo.Frame == frameNumber {
			shared.Logger().Debug(fmt.Sprintf("Frame %d belongs to process PID %d (page path: %v)", frameNumber, pid, pageInfo.Path))
			return true
		}
	}

	shared.Logger().Warn(fmt.Sprintf("Frame %d does not belong to process PID %d", frameNumber, pid))
	return false
}

func (service *WriteMemoryUserService) findPresentPages(table *entity.PageTable, path []int, totalLevels int) []frameInfo {
	var presentPages []frameInfo
	queue := []tableState{{table: table, path: path}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		currentTable := current.table
		currentPath := current.path

		// Si es el último nivel busca las páginas presentes
		if currentTable.Level == totalLevels-1 {
			for i := 0; i < currentTable.EntriesPerLevel; i++ {
				if entry, exists := currentTable.Entries[i]; exists && entry.Present {
					fullPath := make([]int, len(currentPath)+1)
					copy(fullPath, currentPath)
					fullPath[len(currentPath)] = i

					presentPages = append(presentPages, frameInfo{
						Path:  fullPath,
						Frame: entry.Frame,
					})
				}
			}
		} else {
			// En niveles intermedios, agrega las sub-tablas a la cola
			for i := 0; i < currentTable.EntriesPerLevel; i++ {
				if entry, exists := currentTable.Entries[i]; exists && entry.PageTable != nil {
					newPath := make([]int, len(currentPath)+1)
					copy(newPath, currentPath)
					newPath[len(currentPath)] = i

					queue = append(queue, tableState{
						table: entry.PageTable,
						path:  newPath,
					})
				}
			}
		}
	}

	return presentPages
}

func (service *WriteMemoryUserService) applyMemoryDelay() {
	delayMs := shared.GetMemoryConfig().MemoryDelay
	if delayMs > 0 {
		shared.Logger().Info(fmt.Sprintf("Applying write delay: %d ms", delayMs))
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
	}

}
