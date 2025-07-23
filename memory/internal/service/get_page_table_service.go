package service

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
	"time"
)

func GetPageTableServiceFactory() *GetPageTableService {
	return newGetPageTableService()
}

func newGetPageTableService() *GetPageTableService {
	return &GetPageTableService{}
}

type GetPageTableService struct {
}

func (service *GetPageTableService) Execute(ctx context.Context, pid int) (*dto.PageTableDto, errorhandler.ApiError) {
	realMemory := shared.GetRealMemory()

	pcb, exists := realMemory.GetPCB(pid)
	if !exists {
		err := fmt.Errorf("process with PID %d not found in memory", pid)
		return nil, errorhandler.NewNotFoundApiError(ctx, "page table", err.Error(), getPageTableServiceClassName)
	}

	if pcb.PageTable == nil {
		err := fmt.Errorf("page table not found for PID %d", pid)
		return nil, errorhandler.NewNotFoundApiError(ctx, "page table", err.Error(), getPageTableServiceClassName)
	}

	if pcb.Metrics != nil {
		pcb.Metrics.IncrementPageTableAccesses()
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("PID %d - Incrementado PageTableAccesses (total: %d)", pid, pcb.Metrics.PageTableAccesses()))
	}

	memoryConfig := shared.GetMemoryConfig()

	levelPath := make([]int, 0, memoryConfig.NumberOfLevels)
	pageEntries := service.extractPageEntries(pid, pcb.PageTable, levelPath, memoryConfig.NumberOfLevels)

	response := &dto.PageTableDto{
		PidDto:          &dto.PidDto{PID: pid},
		Levels:          memoryConfig.NumberOfLevels,
		EntriesPerLevel: memoryConfig.EntriesPerPage,
		PageEntries:     pageEntries,
	}

	return response, nil
}

func (service *GetPageTableService) extractPageEntries(pid int, table *entity.PageTable, path []int, totalLevels int) []dto.PageTableEntryDto {
	var entries []dto.PageTableEntryDto

	processedLevels := make(map[int]bool)
	queue := []tableState{{table: table, path: path}}

	for len(queue) > 0 {
		// Toma el primer elemento de la cola
		current := queue[0]
		queue = queue[1:]

		currentTable := current.table
		currentPath := current.path

		// Aplicar delay solo una vez por nivel accedido
		if !processedLevels[currentTable.Level] {
			service.applyMemoryDelay()
			processedLevels[currentTable.Level] = true

			pcb, exists := shared.GetRealMemory().GetPCB(pid)
			if exists && pcb.Metrics != nil {
				pcb.Metrics.IncrementPageTableAccesses()
			}
		}

		if currentTable.Level == totalLevels-1 {
			for i := 0; i < currentTable.EntriesPerLevel; i++ {
				entry, exists := currentTable.Entries[i]
				if exists {
					// Construye el path completo de esta entrada
					fullPath := make([]int, len(currentPath)+1)
					copy(fullPath, currentPath)
					fullPath[len(currentPath)] = i

					pageEntry := dto.PageTableEntryDto{
						Path:    fullPath,
						Present: entry.Present,
						Frame:   entry.Frame,
					}
					entries = append(entries, pageEntry)
				}
			}
		} else {
			// En niveles intermedios, agrega las tablas sub-tablas a la cola
			for i := 0; i < currentTable.EntriesPerLevel; i++ {
				entry, exists := currentTable.Entries[i]
				if exists && entry.PageTable != nil {
					// Construye el path para este nivel
					newPath := make([]int, len(currentPath)+1)
					copy(newPath, currentPath)
					newPath[len(currentPath)] = i

					// Agrega la sub-tabla a la cola para procesarla despues
					queue = append(queue, tableState{
						table: entry.PageTable,
						path:  newPath,
					})
				}
			}
		}
	}
	return entries
}

func (service *GetPageTableService) applyMemoryDelay() {
	delayMs := shared.GetMemoryConfig().MemoryDelay
	if delayMs > 0 {
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Applying memory delay for page table access: %d ms", delayMs))
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
	}
}
