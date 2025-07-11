package service

import (
	"context"
	"fmt"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/memory/internal/swap"
)

func SuspendProcessServiceFactory() *SuspendProcessService {
	memoryConfig := shared.GetMemoryConfig()
	swapManager, err := swap.NewSwapManager(memoryConfig.SwapfilePath, memoryConfig.PageSize, memoryConfig.SwapDelay)
	if err != nil {
		shared.Logger().Error("Error creating swap manager: %v", err)
		return nil
	}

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

func (service *SuspendProcessService) ExecuteWithContracts(ctx context.Context, request *contracts.SuspendProcessRequest) (*contracts.SuspendProcessResponse, errorhandler.ApiError) {
	err := service.Execute(ctx, request.PID)
	if err != nil {
		return &contracts.SuspendProcessResponse{
			PID:     request.PID,
			Success: false,
			Message: err.Error(),
		}, err
	}

	return &contracts.SuspendProcessResponse{
		PID:     request.PID,
		Success: true,
		Message: "Process successfully suspended to swap",
	}, nil
}

func (service *SuspendProcessService) Execute(ctx context.Context, pid int) errorhandler.ApiError {
	realMemory := shared.GetRealMemory()

	// Verificar que el proceso existe en memoria
	pcb, exists := realMemory.GetPCB(pid)
	if !exists {
		err := fmt.Errorf("process with PID %d not found in memory", pid)
		return errorhandler.NewNotFoundApiError(ctx, "suspend process", err.Error(), "SuspendProcessService")
	}

	if pcb.PageTable == nil {
		err := fmt.Errorf("page table not found for PID %d", pid)
		return errorhandler.NewNotFoundApiError(ctx, "suspend process", err.Error(), "SuspendProcessService")
	}

	shared.Logger().Info("Starting suspension of process PID %d", pid)

	// Enviar todas las páginas presentes a swap
	err := service.moveProcessToSwap(pcb)
	if err != nil {
		shared.Logger().Error("Error moving process %d to swap: %v", pid, err)
		return errorhandler.NewInternalServerApiError(ctx, "suspend process", "swap operation failed", "SuspendProcessService", err)
	}

	// Liberar todos los frames físicos del proceso
	realMemory.FreeFrames(pid)

	shared.Logger().Info("Process PID %d successfully suspended to swap", pid)

	return nil
}

func (service *SuspendProcessService) moveProcessToSwap(pcb *entity.PcbInMemory) error {
	memoryConfig := shared.GetMemoryConfig()
	realMemory := shared.GetRealMemory()

	// Obtener todas las páginas presentes usando una cola para recorrer la tabla multinivel
	presentPages := service.findPresentPages(pcb.PageTable, []int{}, memoryConfig.NumberOfLevels)

	// Mover cada página presente a swap
	for _, pageInfo := range presentPages {
		// Leer los datos del frame físico
		frameData, err := realMemory.GetFrameData(pageInfo.frame)
		if err != nil {
			return fmt.Errorf("failed to read frame %d: %w", pageInfo.frame, err)
		}

		// Escribir los datos al swap
		pageNumber := service.calculatePageNumber(pageInfo.path, memoryConfig.EntriesPerPage)
		err = service.swapManager.WriteToSwap(pcb.PID, pageNumber, frameData)
		if err != nil {
			return fmt.Errorf("failed to write page %d to swap: %w", pageNumber, err)
		}

		// Marcar la página como no presente y actualizar el frame
		pageInfo.entry.Present = false
		pageInfo.entry.Frame = -1

		shared.Logger().Debug("Page %v (frame %d) moved to swap for PID %d", pageInfo.path, pageInfo.frame, pcb.PID)
	}

	return nil
}

type pageInfo struct {
	path  []int
	entry *entity.PageTableEntry
	frame int
}

func (service *SuspendProcessService) findPresentPages(table *entity.PageTable, currentPath []int, totalLevels int) []pageInfo {
	var presentPages []pageInfo

	// Estructura para mantener el estado de procesamiento
	type tableState struct {
		table *entity.PageTable
		path  []int
	}

	// Cola para procesar las tablas nivel por nivel
	queue := []tableState{{table: table, path: currentPath}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		currentTable := current.table
		currentPath := current.path

		// Si estamos en el último nivel, buscar páginas presentes
		if currentTable.Level == totalLevels-1 {
			for i := 0; i < currentTable.EntriesPerLevel; i++ {
				if entry, exists := currentTable.Entries[i]; exists && entry.Present {
					fullPath := make([]int, len(currentPath)+1)
					copy(fullPath, currentPath)
					fullPath[len(currentPath)] = i

					presentPages = append(presentPages, pageInfo{
						path:  fullPath,
						entry: entry,
						frame: entry.Frame,
					})
				}
			}
		} else {
			// En niveles intermedios, agregar las sub-tablas a la cola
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
