package service

import (
	"context"
	"fmt"

	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/swap"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
)

func ResumeProcessServiceFactory() *ResumeProcessService {
	swapManager := shared.GetSwapManager()
	return newResumeProcessService(swapManager)
}

func newResumeProcessService(swapManager *swap.SwapManager) *ResumeProcessService {
	return &ResumeProcessService{
		swapManager: swapManager,
	}
}

type ResumeProcessService struct {
	swapManager *swap.SwapManager
}

func (service *ResumeProcessService) Execute(ctx context.Context, pid int) (bool, errorhandler.ApiError) {
	realMemory := shared.GetRealMemory()

	// 1. Verifica que el proceso existe en memoria (aunque esté suspendido)
	pcb, exists := realMemory.GetPCB(pid)
	if !exists {
		err := fmt.Errorf("process with PID %d not found in memory", pid)
		return false, errorhandler.NewNotFoundApiError(ctx, "resume process", err.Error(), "ResumeProcessService")
	}

	// 2. Verifica que el proceso tenga tabla de páginas
	if pcb.PageTable == nil {
		err := fmt.Errorf("page table not found for PID %d", pid)
		return false, errorhandler.NewNotFoundApiError(ctx, "resume process", err.Error(), "ResumeProcessService")
	}

	shared.Logger().Info(fmt.Sprintf("Starting resume of process PID %d from swap", pid))

	// 3. Encuentra todas las páginas suspendidas (no presentes)
	suspendedPages := service.findSuspendedPages(pcb.PageTable, []int{}, shared.GetMemoryConfig().NumberOfLevels)

	if len(suspendedPages) == 0 {
		shared.Logger().Info(fmt.Sprintf("Process PID %d has no suspended pages", pid))
		return false, nil
	}

	// 4. Reserva frames físicos para todas las páginas suspendidas
	allocatedFrames, err := realMemory.ReserveFrames(pid, len(suspendedPages))
	if err != nil {
		shared.Logger().Error(fmt.Sprintf("Error reserving frames for PID %d: %v", pid, err))
		return false, errorhandler.NewInternalServerApiError(ctx, "resume process", "frame reservation failed", "ResumeProcessService", err)
	}

	// 5. Mueve las páginas desde swap a memoria física
	if err = service.moveProcessFromSwap(pcb, suspendedPages, allocatedFrames); err != nil {
		// Si falla, liberar los frames reservados para mantener consistencia
		realMemory.FreeFrames(pid)
		shared.Logger().Error(fmt.Sprintf("Error moving process %d from swap: %v", pid, err))
		return false, errorhandler.NewInternalServerApiError(ctx, "resume process", "swap operation failed", "ResumeProcessService", err)
	}

	if pcb.Metrics != nil {
		pcb.Metrics.IncrementSwapIns()
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("PID %d - Páginas restauradas desde SWAP: %d",
			pid, pcb.Metrics.SwapIns()))
	}

	shared.Logger().Info(fmt.Sprintf("Process PID %d successfully resumed from swap", pid))

	return true, nil
}

func (service *ResumeProcessService) findSuspendedPages(table *entity.PageTable, path []int, totalLevels int) []swap.PageInfo {
	var suspendedPages []swap.PageInfo
	queue := []tableState{{table: table, path: path}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		currentTable := current.table
		currentPath := current.path

		// Si es el último nivel busca las páginas suspendidas (no presentes)
		if currentTable.Level == totalLevels-1 {
			for i := 0; i < currentTable.EntriesPerLevel; i++ {
				entry, exists := currentTable.Entries[i]
				if exists && !entry.Present {
					fullPath := make([]int, len(currentPath)+1)
					copy(fullPath, currentPath)
					fullPath[len(currentPath)] = i

					suspendedPages = append(suspendedPages, swap.PageInfo{
						Path:  fullPath,
						Entry: entry,
						Frame: -1, // Actualmente no tiene frame asignado
					})
				}
			}
		} else {
			// En niveles intermedios, agrega las sub-tablas a la cola para procesarlas
			for i := 0; i < currentTable.EntriesPerLevel; i++ {
				entry, exists := currentTable.Entries[i]
				if exists && entry.PageTable != nil {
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

	return suspendedPages
}

func (service *ResumeProcessService) moveProcessFromSwap(pcb *entity.PcbInMemory, suspendedPages []swap.PageInfo, allocatedFrames []int) error {
	memoryConfig := shared.GetMemoryConfig()
	realMemory := shared.GetRealMemory()

	// Mueve cada página suspendida desde swap a memoria física
	for i, pageInfo := range suspendedPages {
		if i >= len(allocatedFrames) {
			return fmt.Errorf("not enough allocated frames for suspended pages")
		}

		// Calcula el número de página basado en el path multinivel
		pageNumber := service.calculatePageNumber(pageInfo.Path, memoryConfig.EntriesPerPage)

		// Lee los datos desde swap
		swapData, err := service.swapManager.ReadFromSwap(pcb.PID, pageNumber)
		if err != nil {
			return fmt.Errorf("failed to read page %d from swap: %w", pageNumber, err)
		}

		// Asigna el frame físico reservado
		assignedFrame := allocatedFrames[i]

		// Escribe los datos al frame físico
		err = realMemory.WriteFrameData(assignedFrame, swapData)
		if err != nil {
			return fmt.Errorf("failed to write data to frame %d: %w", assignedFrame, err)
		}

		// Actualiza la entrada de la tabla de páginas
		pageInfo.Entry.Present = true
		pageInfo.Entry.Frame = assignedFrame

		shared.Logger().Debug(fmt.Sprintf("Page %v moved from swap to frame %d for PID %d", pageInfo.Path, assignedFrame, pcb.PID))
	}

	return nil
}

func (service *ResumeProcessService) calculatePageNumber(path []int, entriesPerLevel int) int {
	pageNumber := 0
	multiplier := 1

	// Calcula el número de página basado en el path multinivel
	for i := len(path) - 1; i >= 0; i-- {
		pageNumber += path[i] * multiplier
		multiplier *= entriesPerLevel
	}

	return pageNumber
}
