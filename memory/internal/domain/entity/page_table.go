package entity

type PageTable struct {
	Levels          int
	EntriesPerLevel int
	Root            map[int]any
}

type PageTableEntry struct {
	Used       bool
	FrameIndex int // Apunta al marco en memoria (-1) si no esta en memoria fisica
}

func NewPageTable(levels int, entriesPerLevel int) *PageTable {
	return &PageTable{
		Levels:          levels,
		EntriesPerLevel: entriesPerLevel,
		Root:            make(map[int]any),
	}
}

/*
func (pt *PageTable) ResolveAddress(addr int, metricsUpdater func()) (int, error) {
	current := pt.Root
	for level := 0; level < pt.Levels-1; level++ {
		index := getLevelIndex(addr, level, pt.EntriesPerLevel, pt.Levels)
		metricsUpdater() // ← Simula delay y cuenta acceso

		next, ok := current[index]
		if !ok {
			next = make(map[int]interface{})
			current[index] = next
		}

		current = next.(map[int]interface{})
	}

	// Último nivel
	index := getLevelIndex(addr, pt.Levels-1, pt.EntriesPerLevel, pt.Levels)
	metricsUpdater()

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
*/

/*
func getLevelIndex(addr int, level int, entries int, totalLevels int) int {
	bitsPerLevel := 0
	for entries > 1 {
		entries >>= 1
		bitsPerLevel++
	}
	shift := (totalLevels - level - 1) * bitsPerLevel
	mask := (1 << bitsPerLevel) - 1
	return (addr >> shift) & mask
}
*/

/*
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
*/
