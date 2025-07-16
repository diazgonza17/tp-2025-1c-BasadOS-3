package service

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/swap"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
)

// Estructura para mantener el estado de procesamiento

func SuspendProcessServiceFactory() *SuspendProcessService {
	swapManager := shared.GetSwapManager()
	return newSuspendProcessService(swapManager)
}

func newSuspendProcessService(swapManager *swap.SwapManager) *SuspendProcessService {
	return &SuspendProcessService{
		swapManager: swapManager,
	}
}

type SuspendProcessService struct {
	swapManager *swap.SwapManager
}

func (service *SuspendProcessService) Execute(ctx context.Context, pid int) errorhandler.ApiError {
	realMemory := shared.GetRealMemory()

	// 1. Verifica que el proceso existe en memoria
	pcb, exists := realMemory.GetPCB(pid)
	if !exists {
		err := fmt.Errorf("process with PID %d not found in memory", pid)
		return errorhandler.NewNotFoundApiError(ctx, "suspend process", err.Error(), "SuspendProcessService")
	}

	// 2. Verifica que el proceso tenga paginas
	if pcb.PageTable == nil {
		err := fmt.Errorf("page table not found for PID %d", pid)
		return errorhandler.NewNotFoundApiError(ctx, "suspend process", err.Error(), "SuspendProcessService")
	}

	shared.Logger().Info("Starting suspension of process PID %d", pid)

	presentPages := service.findPresentPages(pcb.PageTable, []int{}, shared.GetMemoryConfig().NumberOfLevels)

	// 3. Envia todas las páginas presentes a swap
	if err := service.moveProcessToSwap(pcb); err != nil {
		shared.Logger().Error("Error moving process %d to swap: %v", pid, err)
		return errorhandler.NewInternalServerApiError(ctx, "suspend process", "swap operation failed", "SuspendProcessService", err)
	}

	if pcb.Metrics != nil {
		pcb.Metrics.IncrementSwapOutsBy(len(presentPages))
		shared.Logger().ScreenLogger().Debug("PID %d - Páginas movidas a SWAP: %d (total SwapOuts: %d)",
			pid, len(presentPages), pcb.Metrics.SwapOuts())
	}

	// 4. Libera todos los frames físicos del proceso
	realMemory.FreeFrames(pid)

	shared.Logger().Info(fmt.Sprintf("Process PID %d successfully suspended to swap", pid))

	return nil
}

func (service *SuspendProcessService) moveProcessToSwap(pcb *entity.PcbInMemory) error {
	memoryConfig := shared.GetMemoryConfig()
	realMemory := shared.GetRealMemory()

	presentPages := service.findPresentPages(pcb.PageTable, []int{}, memoryConfig.NumberOfLevels)

	// Mueve cada página presente a swap
	for _, pageInfo := range presentPages {

		frameData, err := realMemory.GetFrameData(pageInfo.Frame)
		if err != nil {
			return fmt.Errorf("failed to read frame %d: %w", pageInfo.Frame, err)
		}

		pageNumber := service.calculatePageNumber(pageInfo.Path, memoryConfig.EntriesPerPage)

		if err = service.swapManager.WriteToSwap(pcb.PID, pageNumber, frameData); err != nil {
			return fmt.Errorf("failed to write page %d to swap: %w", pageNumber, err)
		}

		// Actualiza data de la pagina (fue quitada de la memoria)
		pageInfo.Entry.Present = false
		pageInfo.Entry.Frame = -1

		shared.Logger().Debug("Page %v (frame %d) moved to swap for PID %d", pageInfo.Path, pageInfo.Frame, pcb.PID)
	}

	return nil
}

func (service *SuspendProcessService) findPresentPages(table *entity.PageTable, path []int, totalLevels int) []swap.PageInfo {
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

func (service *SuspendProcessService) calculatePageNumber(path []int, entriesPerLevel int) int {
	pageNumber := 0
	multiplier := 1

	// Calcular el número de página basado en el path multinivel
	for i := len(path) - 1; i >= 0; i-- {
		pageNumber += path[i] * multiplier
		multiplier *= entriesPerLevel
	}

	return pageNumber
}
