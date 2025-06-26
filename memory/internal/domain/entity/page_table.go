package entity

import (
	"errors"
	"math"
)

type PageTable struct {
	Levels          int
	EntriesPerLevel int
	Root            map[int]any
}

type PageTableEntry struct {
	Present    bool
	FrameIndex int // Apunta al marco en memoria (-1) si no esta en memoria fisica
}

func NewPageTable(levels int, entriesPerLevel int) *PageTable {
	return &PageTable{
		Levels:          levels,
		EntriesPerLevel: entriesPerLevel,
		Root:            make(map[int]any),
	}
}

// ResolveAddress resuelve una dirección virtual a un frame físico
func (table *PageTable) ResolveAddress(addr int, metricsUpdater func()) (int, error) {
	current := table.Root
	for level := 0; level < table.Levels-1; level++ {
		index := getLevelIndex(addr, level, table.EntriesPerLevel, table.Levels)
		metricsUpdater() // ← Simula delay y cuenta acceso

		next, ok := current[index]
		if !ok {
			return -1, errors.New("page not present")
		}

		current = next.(map[int]interface{})
	}

	// Último nivel
	index := getLevelIndex(addr, table.Levels-1, table.EntriesPerLevel, table.Levels)
	metricsUpdater() // Simula acceso al último nivel

	entry, ok := current[index]
	if !ok {
		return -1, errors.New("page not present")
	}

	page := entry.(PageTableEntry)
	if !page.Present {
		return -1, errors.New("page not present")
	}

	return page.FrameIndex, nil
}

// Map mapea una dirección virtual a un frame físico
func (table *PageTable) Map(addr int, frame int) {
	current := table.Root
	for level := 0; level < table.Levels-1; level++ {
		index := getLevelIndex(addr, level, table.EntriesPerLevel, table.Levels)
		if _, ok := current[index]; !ok {
			current[index] = make(map[int]any)
		}
		current = current[index].(map[int]any)
	}
	index := getLevelIndex(addr, table.Levels-1, table.EntriesPerLevel, table.Levels)
	current[index] = PageTableEntry{
		Present:    true,
		FrameIndex: frame,
	}
}

// Unmap desmapea una dirección virtual
func (table *PageTable) Unmap(addr int) {
	current := table.Root
	for level := 0; level < table.Levels-1; level++ {
		index := getLevelIndex(addr, level, table.EntriesPerLevel, table.Levels)
		next, ok := current[index]
		if !ok {
			return // No está mapeada
		}
		current = next.(map[int]interface{})
	}

	index := getLevelIndex(addr, table.Levels-1, table.EntriesPerLevel, table.Levels)
	delete(current, index)
}

// GetPageNumber calcula el número de página para una dirección virtual
func (table *PageTable) GetPageNumber(addr int) int {
	pageSize := int(math.Pow(float64(table.EntriesPerLevel), float64(table.Levels)))
	return addr / pageSize
}

// CreateInitialMapping crea el mapeo inicial de tabla de paginas para un proceso
func (table *PageTable) CreateInitialMapping(processSize int, allocatedFrames []int, pageSize int) {
	pagesNeeded := int(math.Ceil(float64(processSize) / float64(pageSize)))

	for i := 0; i < pagesNeeded && i < len(allocatedFrames); i++ {
		virtualAddr := i * pageSize
		frameIndex := allocatedFrames[i]
		table.Map(virtualAddr, frameIndex)
	}
}

// getLevelIndex calcula el índice para un nivel específico de la tabla
func getLevelIndex(addr int, level int, entries int, totalLevels int) int {
	bitsPerLevel := 0
	temp := entries
	for temp > 1 {
		temp >>= 1
		bitsPerLevel++
	}
	shift := (totalLevels - level - 1) * bitsPerLevel
	mask := (1 << bitsPerLevel) - 1
	return (addr >> shift) & mask
}
