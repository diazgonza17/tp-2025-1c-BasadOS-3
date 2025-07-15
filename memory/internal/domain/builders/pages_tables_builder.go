package builders

import "github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"

func NewPageTableBuilder(levels, entriesPerLevel int) *PageTableBuilder {
	return &PageTableBuilder{
		Levels:          levels,
		EntriesPerLevel: entriesPerLevel,
	}
}

type PageTableBuilder struct {
	Levels          int
	EntriesPerLevel int
}

func (builder *PageTableBuilder) BuildMultiLevelTable(pcbInMemory *entity.PcbInMemory) {
	pcbInMemory.PageTable = builder.buildLevel(0)
}

func (builder *PageTableBuilder) buildLevel(currentLevel int) *entity.PageTable {
	table := entity.NewPageTable(currentLevel, builder.EntriesPerLevel)

	// Si no es el último nivel, crea las tablas de páginas para las entradas.
	if currentLevel < builder.Levels-1 {
		for i := 0; i < builder.EntriesPerLevel; i++ {
			table.Entries[i] = &entity.PageTableEntry{
				PageTable: builder.buildLevel(currentLevel + 1),
				Frame:     -1,
			}
		}
	}

	return table
}
