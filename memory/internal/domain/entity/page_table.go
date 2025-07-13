package entity

type PageTable struct {
	Level           int
	EntriesPerLevel int
	Entries         map[int]*PageTableEntry
}

type PageTableEntry struct {
	PageTable *PageTable
	Present   bool
	Frame     int // Apunta al marco en memoria (-1) si no esta en memoria fisica
}

func NewPageTable(currentLevel, entriesPerLevel int) *PageTable {
	return &PageTable{
		Level:           currentLevel,
		EntriesPerLevel: entriesPerLevel,
		Entries:         make(map[int]*PageTableEntry, entriesPerLevel),
	}
}

//// ResolveAddress resuelve una dirección virtual a un frame físico
//func (table *PageTable) ResolveAddress(addr int, metricsUpdater func()) (int, error) {
//	current := table.Root
//	for level := 0; level < table.Levels-1; level++ {
//		index := getLevelIndex(addr, level, table.EntriesPerLevel, table.Levels)
//		metricsUpdater() // ← Simula delay y cuenta acceso
//
//		next, ok := current[index]
//		if !ok {
//			return -1, errors.New("page not present")
//		}
//
//		current = next.(map[int]interface{})
//	}
//
//	// Último nivel
//	index := getLevelIndex(addr, table.Levels-1, table.EntriesPerLevel, table.Levels)
//	metricsUpdater() // Simula acceso al último nivel
//
//	entry, ok := current[index]
//	if !ok {
//		return -1, errors.New("page not present")
//	}
//
//	page := entry.(PageTableEntry)
//	if !page.Present {
//		return -1, errors.New("page not present")
//	}
//
//	return page.Frame, nil
//}
//
//// Map mapea una dirección virtual a un frame físico
//func (table *PageTable) Map(addr int, frame int) {
//	current := table.Root
//	for level := 0; level < table.Levels-1; level++ {
//		index := getLevelIndex(addr, level, table.EntriesPerLevel, table.Levels)
//		if _, ok := current[index]; !ok {
//			current[index] = make(map[int]any)
//		}
//		current = current[index].(map[int]any)
//	}
//	index := getLevelIndex(addr, table.Levels-1, table.EntriesPerLevel, table.Levels)
//	current[index] = PageTableEntry{
//		Present:    true,
//		Frame: frame,
//	}
//}
//
//// Unmap desmapea una dirección virtual
//func (table *PageTable) Unmap(addr int) {
//	current := table.Root
//	for level := 0; level < table.Levels-1; level++ {
//		index := getLevelIndex(addr, level, table.EntriesPerLevel, table.Levels)
//		next, ok := current[index]
//		if !ok {
//			return // No está mapeada
//		}
//		current = next.(map[int]interface{})
//	}
//
//	index := getLevelIndex(addr, table.Levels-1, table.EntriesPerLevel, table.Levels)
//	delete(current, index)
//}
//
//// GetPageNumber calcula el número de página para una dirección virtual
//func (table *PageTable) GetPageNumber(addr int) int {
//	pageSize := int(math.Pow(float64(table.EntriesPerLevel), float64(table.Levels)))
//	return addr / pageSize
//}
//
//// getLevelIndex calcula el índice para un nivel específico de la tabla
//func getLevelIndex(addr int, level int, entries int, totalLevels int) int {
//	bitsPerLevel := 0
//	temp := entries
//	for temp > 1 {
//		temp >>= 1
//		bitsPerLevel++
//	}
//	shift := (totalLevels - level - 1) * bitsPerLevel
//	mask := (1 << bitsPerLevel) - 1
//	return (addr >> shift) & mask
//}
