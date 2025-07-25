package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/memory/internal/repository"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/swap"
)

func DumpMemoryServiceFactory() *DumpMemoryService {
	return newDumpMemoryService(
		repository.KernelRepositoryFactory(),
	)
}

func newDumpMemoryService(kernelRepository repository.BaseKernelRepository) *DumpMemoryService {
	return &DumpMemoryService{
		kernelRepository: kernelRepository,
	}
}

type DumpMemoryService struct {
	kernelRepository repository.BaseKernelRepository
}

func (service *DumpMemoryService) Execute(ctx context.Context, pid int) errorhandler.ApiError {
	var operationResult bool

	defer func() {
		request := &dto.DumpFinalizationMessage{
			PidDto:  &dto.PidDto{PID: pid},
			Success: operationResult,
		}
		networkErr := service.kernelRepository.InformDumpFinalizationStatus(ctx, request)
		if networkErr != nil {
			shared.Logger().ScreenLogger().Error("error trying to inform dump finalization status", networkErr)
		}
	}()

	realMemory := shared.GetRealMemory()

	// 1. Verificar que el proceso existe en memoria
	pcb, exists := realMemory.GetPCB(pid)
	if !exists {
		err := fmt.Errorf("process with PID %d not found in memory", pid)
		return errorhandler.NewNotFoundApiError(ctx, "dump memory", err.Error(), dumpMemoryClassName)
	}

	if pcb.PageTable == nil {
		err := fmt.Errorf("page table not found for PID %d", pid)
		return errorhandler.NewNotFoundApiError(ctx, "dump memory", err.Error(), dumpMemoryClassName)
	}

	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Starting memory dump for process PID %d", pid))

	shared.Logger().Info(fmt.Sprintf("## PID: %d - Memory Dump solicitado", pid))

	// 2. Encontrar todas las páginas presentes en memoria
	presentPages := service.findPresentPages(pid, pcb.PageTable, []int{}, shared.GetMemoryConfig().NumberOfLevels)

	if len(presentPages) == 0 {
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Process PID %d has no pages present in memory", pid))
		err := fmt.Errorf("no pages present in memory for PID %d", pid)
		return errorhandler.NewBadRequestApiError(ctx, "dump memory", dumpMemoryClassName, err)
	}

	// 3. Crear el archivo de dump
	dumpFileName := service.generateDumpFileName(pid)
	dumpFilePath := filepath.Join(shared.GetMemoryConfig().DumpPath, dumpFileName)

	// Crear directorio si no existe
	if err := os.MkdirAll(shared.GetMemoryConfig().DumpPath, 0755); err != nil {
		shared.Logger().ScreenLogger().Error(fmt.Sprintf("Error creating dump directory: %v", err))
		return errorhandler.NewInternalServerApiError(ctx, "dump memory", "failed to create dump directory", dumpMemoryClassName, err)
	}

	// 4. Escribir el contenido de la memoria al archivo
	if err := service.writeMemoryToFile(dumpFilePath, presentPages, pcb.Size); err != nil {
		shared.Logger().ScreenLogger().Error(fmt.Sprintf("Error writing memory dump for PID %d: %v", pid, err))
		return errorhandler.NewInternalServerApiError(ctx, "dump memory", "failed to write memory dump", dumpMemoryClassName, err)
	}

	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Memory dump completed for PID %d: %s", pid, dumpFileName))
	operationResult = true

	return nil
}

func (service *DumpMemoryService) generateDumpFileName(pid int) string {
	timestamp := time.Now().Format(time.RFC3339) // time.RFC3339 Formato: 2006-01-02T15:04:05Z07:00 "2006-01-02T15-04-05Z07-00"
	return fmt.Sprintf("%d-%s.dmp", pid, timestamp)
}

func (service *DumpMemoryService) findPresentPages(pid int, table *entity.PageTable, path []int, totalLevels int) []swap.PageInfo {
	var presentPages []swap.PageInfo
	processedLevels := make(map[int]bool)

	// Usar una función recursiva en lugar de BFS para garantizar orden consistente
	service.findPresentPagesRecursive(pid, table, path, totalLevels, &presentPages, processedLevels)

	return presentPages
}

func (service *DumpMemoryService) findPresentPagesRecursive(pid int, table *entity.PageTable, path []int, totalLevels int, presentPages *[]swap.PageInfo, processedLevels map[int]bool) {
	// Aplicar delay solo una vez por nivel accedido
	if !processedLevels[table.Level] {
		service.applyMemoryDelay()
		processedLevels[table.Level] = true

		pcb, exists := shared.GetRealMemory().GetPCB(pid)
		if exists && pcb.Metrics != nil {
			pcb.Metrics.IncrementPageTableAccesses()
		}
	}

	// Si es el último nivel busca las páginas presentes
	if table.Level == totalLevels-1 {
		// Recorrer en orden secuencial para garantizar consistencia
		for i := 0; i < table.EntriesPerLevel; i++ {
			if entry, exists := table.Entries[i]; exists && entry.Present {
				fullPath := make([]int, len(path)+1)
				copy(fullPath, path)
				fullPath[len(fullPath)-1] = i

				*presentPages = append(*presentPages, swap.PageInfo{
					Path:  fullPath,
					Entry: entry,
					Frame: entry.Frame,
				})
			}
		}
	} else {
		// En niveles intermedios, recursivamente procesar sub-tablas en orden
		for i := 0; i < table.EntriesPerLevel; i++ {
			if entry, exists := table.Entries[i]; exists && entry.PageTable != nil {
				newPath := make([]int, len(path)+1)
				copy(newPath, path)
				newPath[len(newPath)-1] = i

				service.findPresentPagesRecursive(pid, entry.PageTable, newPath, totalLevels, presentPages, processedLevels)
			}
		}
	}
}

func (service *DumpMemoryService) writeMemoryToFile(filePath string, presentPages []swap.PageInfo, processSize int) error {
	realMemory := shared.GetRealMemory()
	pageSize := shared.GetMemoryConfig().PageSize

	// Debug: mostrar páginas encontradas antes del ordenamiento
	shared.Logger().ScreenLogger().Debug("Pages found before sorting:")
	for i, pageInfo := range presentPages {
		pageNumber := service.calculatePageNumber(pageInfo.Path, shared.GetMemoryConfig().EntriesPerPage)
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("  [%d] Path: %v, PageNumber: %d, Frame: %d", i, pageInfo.Path, pageNumber, pageInfo.Frame))
	}

	// Crear el archivo
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create dump file: %w", err)
	}
	defer func() { _ = file.Close() }()

	// Ordenar las páginas por número de página para escribir en orden secuencial
	sortedPages := service.sortPagesByNumber(presentPages)

	// Debug: mostrar páginas después del ordenamiento
	shared.Logger().ScreenLogger().Debug("Pages after sorting:")
	for i, pageInfo := range sortedPages {
		pageNumber := service.calculatePageNumber(pageInfo.Path, shared.GetMemoryConfig().EntriesPerPage)
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("  [%d] Path: %v, PageNumber: %d, Frame: %d", i, pageInfo.Path, pageNumber, pageInfo.Frame))
	}

	// Escribir cada página al archivo de manera consecutiva (sin huecos)
	for i, pageInfo := range sortedPages {
		// Calcular el offset en el archivo basado en el índice secuencial
		fileOffset := int64(i * pageSize)

		// Calcular el número de página para logging
		pageNumber := service.calculatePageNumber(pageInfo.Path, shared.GetMemoryConfig().EntriesPerPage)

		// Leer el contenido del frame físico
		frameData, err := realMemory.GetFrameData(pageInfo.Frame)
		if err != nil {
			return fmt.Errorf("failed to read frame %d: %w", pageInfo.Frame, err)
		}

		// Debug: mostrar contenido de la página
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Frame %d content (first 20 bytes): %q", pageInfo.Frame, string(frameData[:min(20, len(frameData))])))

		// Escribir al archivo en la posición correspondiente
		if _, writeErr := file.WriteAt(frameData, fileOffset); writeErr != nil {
			return fmt.Errorf("failed to write page %d to dump file: %w", pageNumber, writeErr)
		}

		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Dumped page %d (frame %d) to offset %d", pageNumber, pageInfo.Frame, fileOffset))
	}

	return nil
}

func (service *DumpMemoryService) sortPagesByNumber(pages []swap.PageInfo) []swap.PageInfo {
	entriesPerPage := shared.GetMemoryConfig().EntriesPerPage

	// Usar sort.Slice para ordenación más robusta
	sort.Slice(pages, func(i, j int) bool {
		pageNumI := service.calculatePageNumber(pages[i].Path, entriesPerPage)
		pageNumJ := service.calculatePageNumber(pages[j].Path, entriesPerPage)
		return pageNumI < pageNumJ
	})

	return pages
}

func (service *DumpMemoryService) calculatePageNumber(path []int, entriesPerLevel int) int {
	pageNumber := 0
	multiplier := 1

	// Calcular el número de página basado en el path multinivel
	for i := len(path) - 1; i >= 0; i-- {
		pageNumber += path[i] * multiplier
		multiplier *= entriesPerLevel
	}

	return pageNumber
}

func (service *DumpMemoryService) applyMemoryDelay() {
	delayMs := shared.GetMemoryConfig().MemoryDelay
	if delayMs > 0 {
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Applying memory delay for page table access: %d ms", delayMs))
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
	}
}

// Helper function for min
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
