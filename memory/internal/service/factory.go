package service

import (
	"github.com/sisoputnfrba/tp-golang/memory/config"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain"
	"github.com/sisoputnfrba/tp-golang/memory/internal/manager"
	"github.com/sisoputnfrba/tp-golang/memory/internal/swap"
)

func UserMemoryServiceFactory(cfg config.Config) *UserMemoryService {
	mem := domain.NewMemory(config.MemorySize, config.PageSize)
	op := manager.NewOperationManager()

	swapMgr, err := swap.NewSwapManager(config.SwapfilePath, config.PageSize, config.SwapDelay)
	if err != nil {
		panic("No se pudo iniciar SwapManager")
	}

	return &UserMemoryService{
		memory:               mem,
		pageTableByPID:       make(map[int]*domain.PageTable),
		instructionsByPID:    make(map[int][]domain.Instruction),
		allocatedFramesByPID: make(map[int][]int),
		opManager:            op,
		swap:                 swapMgr,
		delayMs:              config.MemoryDelay,
		levels:               config.NumberOfLevels,
		entriesPerLevel:      config.EntriesPerPage,
	}
}
