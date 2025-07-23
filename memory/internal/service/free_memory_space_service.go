package service

import (
	"context"
	"fmt"

	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/swap"
)

const freeMemorySpaceClassName = "FreeMemorySpaceService"

func FreeMemorySpaceServiceFactory() *FreeMemorySpaceService {
	return newFreeMemorySpaceService(shared.GetSwapManager())
}

func newFreeMemorySpaceService(swapManager *swap.SwapManager) *FreeMemorySpaceService {
	return &FreeMemorySpaceService{
		swapManager: swapManager,
	}
}

type FreeMemorySpaceService struct {
	swapManager *swap.SwapManager
}

func (service *FreeMemorySpaceService) Execute(ctx context.Context, request *contracts.FreeMemorySpaceRequest) (*dto.BooleanResultDto, error) {
	realMemory := shared.GetRealMemory()
	pid := request.PID

	// 1. Verificar que el proceso existe en memoria
	pcb, exists := realMemory.GetPCB(pid)
	if !exists {
		shared.Logger().Warn(fmt.Sprintf("Process with PID %d not found in memory during free operation", pid))
		return &dto.BooleanResultDto{Success: false}, nil
	}

	if pcb.Metrics != nil {
		shared.Logger().Info(
			fmt.Sprintf(
				"## PID: %d - Proceso Destruido - Métricas - Accesos Tabla Páginas: %d; Instrucciones Solicitadas: %d; SWAP: %d; Memoria Principal: %d; Lecturas Memoria: %d; Escrituras Memoria: %d",
				pcb.PID,
				pcb.Metrics.PageTableAccesses(),
				pcb.Metrics.InstructionsFetched(),
				pcb.Metrics.SwapOuts(),
				pcb.Metrics.SwapIns(),
				pcb.Metrics.MemoryReads(),
				pcb.Metrics.MemoryWrites(),
			),
		)
	}

	shared.Logger().Info(fmt.Sprintf("Starting memory deallocation for process PID %d", pid))

	// 2. Liberar el espacio en swap (si existe)
	service.swapManager.FreeSwapSpace(pid)
	shared.Logger().Debug(fmt.Sprintf("Freed swap space for PID %d", pid))

	// 3. Limpiar las tablas de páginas del proceso
	if pcb.PageTable != nil {
		service.cleanPageTables(pcb.PageTable)
		shared.Logger().Debug(fmt.Sprintf("Cleaned page tables for PID %d", pid))
	}

	// 4. Liberar todos los frames físicos del proceso
	realMemory.FreeFrames(pid)
	shared.Logger().Debug(fmt.Sprintf("Freed physical frames for PID %d", pid))

	// 5. Desregistrar el PCB del proceso
	realMemory.UnregisterPCB(pid)
	shared.Logger().Debug(fmt.Sprintf("Unregistered PCB for PID %d", pid))

	shared.Logger().Info(fmt.Sprintf("Memory successfully freed for process PID %d", pid))

	return &dto.BooleanResultDto{Success: true}, nil
}

// cleanPageTables limpia recursivamente todas las tablas de páginas usando BFS
func (service *FreeMemorySpaceService) cleanPageTables(rootTable *entity.PageTable) {
	if rootTable == nil {
		return
	}

	// Usar BFS para recorrer y limpiar todas las tablas
	queue := []*entity.PageTable{rootTable}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current == nil {
			continue
		}

		// Limpiar las entradas de la tabla actual
		for i := 0; i < current.EntriesPerLevel; i++ {
			if entry, exists := current.Entries[i]; exists {
				// Si tiene sub-tabla, agregarla a la cola para limpieza
				if entry.PageTable != nil {
					queue = append(queue, entry.PageTable)
				}

				// Limpiar la entrada
				entry.Present = false
				entry.Frame = -1
				entry.PageTable = nil
			}
		}

		// Limpiar el mapa de entradas
		current.Entries = make(map[int]*entity.PageTableEntry)
	}
}
