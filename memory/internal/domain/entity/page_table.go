package entity

import (
	"errors"
	"math"
)

type PageTable struct {
	Levels          int
	EntriesPerLevel int
	Root            map[int]interface{}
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
func (pt *PageTable) ResolveAddress(addr int, metricsUpdater func()) (int, error) {
	current := pt.Root
	for level := 0; level < pt.Levels-1; level++ {
		index := getLevelIndex(addr, level, pt.EntriesPerLevel, pt.Levels)
		metricsUpdater() // ← Simula delay y cuenta acceso

		next, ok := current[index]
		if !ok {
			return -1, errors.New("page not present")
		}

		current = next.(map[int]interface{})
	}

	// Último nivel
	index := getLevelIndex(addr, pt.Levels-1, pt.EntriesPerLevel, pt.Levels)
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
func (pt *PageTable) Map(addr int, frame int) {
	current := pt.Root
	for level := 0; level < pt.Levels-1; level++ {
		index := getLevelIndex(addr, level, pt.EntriesPerLevel, pt.Levels)
		if _, ok := current[index]; !ok {
			current[index] = make(map[int]interface{})
		}
		current = current[index].(map[int]interface{})
	}
	index := getLevelIndex(addr, pt.Levels-1, pt.EntriesPerLevel, pt.Levels)
	current[index] = PageTableEntry{
		Present:    true,
		FrameIndex: frame,
	}
}

// Unmap desmapea una dirección virtual
func (pt *PageTable) Unmap(addr int) {
	current := pt.Root
	for level := 0; level < pt.Levels-1; level++ {
		index := getLevelIndex(addr, level, pt.EntriesPerLevel, pt.Levels)
		next, ok := current[index]
		if !ok {
			return // No está mapeada
		}
		current = next.(map[int]interface{})
	}

	index := getLevelIndex(addr, pt.Levels-1, pt.EntriesPerLevel, pt.Levels)
	delete(current, index)
}

// GetPageNumber calcula el número de página para una dirección virtual
func (pt *PageTable) GetPageNumber(addr int) int {
	pageSize := int(math.Pow(float64(pt.EntriesPerLevel), float64(pt.Levels)))
	return addr / pageSize
}

// CreateInitialMapping crea el mapeo inicial para un proceso
func (pt *PageTable) CreateInitialMapping(processSize int, allocatedFrames []int, pageSize int) {
	pagesNeeded := int(math.Ceil(float64(processSize) / float64(pageSize)))

	for i := 0; i < pagesNeeded && i < len(allocatedFrames); i++ {
		virtualAddr := i * pageSize
		frameIndex := allocatedFrames[i]
		pt.Map(virtualAddr, frameIndex)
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
