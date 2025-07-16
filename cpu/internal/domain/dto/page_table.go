package dto

type FrameDto struct {
	Frame int `json:"frame"`
}
type PageTableDto struct {
	*PidDto
	Levels          int                 `json:"levels"`
	EntriesPerLevel int                 `json:"entries_per_level"`
	PageEntries     []PageTableEntryDto `json:"page_entries"`
}

type PageTableEntryDto struct {
	Path    []int `json:"path"`
	Present bool  `json:"present"`
	Frame   int   `json:"frame"`
}
