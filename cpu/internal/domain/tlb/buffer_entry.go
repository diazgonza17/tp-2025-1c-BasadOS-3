package tlb

import "time"

type TranslationLookAsideBufferEntry struct {
	PageNumber  int       //pagina logica
	FrameNumber int       //marco fisico
	LeastUsed   time.Time //LRU
	InsertedAt  time.Time //FIFO
}
