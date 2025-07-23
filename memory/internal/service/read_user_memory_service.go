package service

import (
	"context"
	"fmt"
	"time"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/swap"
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

	// 2. Verificar que el frame pertenece al proceso y está presente en memoria
	if !service.validateFrameIsPresentInMemory(pcb, frameNumber) {
		err := fmt.Errorf("frame %d is not present in memory for process PID %d", frameNumber, pid)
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
		shared.Logger().Error(fmt.Sprintf("Error reading frame %d: %v", frameNumber, err))
		return "", errorhandler.NewInternalServerApiError(ctx, "read user memory", "frame read failed", readUserMemoryClassName, err)
	}

	// 5. Aplicar delay de acceso a memoria
	service.applyMemoryDelay()

	// 6. Extraer el contenido solicitado
	content := string(frameData[offset : offset+size])

	physicalAddress := frameNumber*shared.GetMemoryConfig().PageSize + offset
	shared.Logger().ScreenLogger().Info(fmt.Sprintf("## PID: %d - Lectura - Dir. Física: %d - Tamaño: %d", pid, physicalAddress, size))

	shared.Logger().Info(fmt.Sprintf("Successfully read %d bytes from frame %d (offset %d) for PID %d: %s", size, frameNumber, offset, pid, content))

	if pcb.Metrics != nil {
		pcb.Metrics.IncrementMemoryReads()
		shared.Logger().Info(fmt.Sprintf("PID %d - Incrementado MemoryReads (total: %d)", pid, pcb.Metrics.MemoryReads()))
	}

	// 7. Actualizar timestamp del PCB
	pcb.UpdatedAt = time.Now()

	return content, nil
}

func (service *ReadMemoryUserService) validateFrameIsPresentInMemory(pcb *entity.PcbInMemory, frameNumber int) bool {
	if pcb.PageTable == nil {
		return false
	}

	memoryConfig := shared.GetMemoryConfig()

	// Buscar si el frame está presente en alguna página del proceso
	presentPages := service.findPresentPages(pcb.PageTable, []int{}, memoryConfig.NumberOfLevels)

	for _, pageInfo := range presentPages {
		if pageInfo.Frame == frameNumber {
			return true
		}
	}

	return false
}

func (service *ReadMemoryUserService) findPresentPages(table *entity.PageTable, path []int, totalLevels int) []swap.PageInfo {
	var presentPages []swap.PageInfo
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

					presentPages = append(presentPages, swap.PageInfo{
						Path:  fullPath,
						Entry: entry,
						Frame: entry.Frame,
					})
				}
			}
		} else {
			// En niveles intermedios, agrega las sub-tablas a la cola para procesarlas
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

func (service *ReadMemoryUserService) applyMemoryDelay() {
	delayMs := shared.GetMemoryConfig().MemoryDelay
	if delayMs > 0 {
		shared.Logger().Info(fmt.Sprintf("Applying read delay: %d ms", delayMs))
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
	}
}
