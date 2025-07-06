package tlb

import (
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/enum"
	"strings"
)

type TranslateTlbData struct {
	Pid        int
	Entries    []int
	PageNumber int
	Offset     int
}

func TranslationLookAsideBufferFactory() *TranslationLookAsideBuffer {
	config := shared.GetCpuConfig()

	entries := make([]TranslationLookAsideBufferEntry, 0, config.TlbEntries)
	replacementAlgorithm := strings.ToUpper(config.TlbReplacement)
	capacity := config.TlbEntries

	return newTlb(entries, capacity, replacementAlgorithm)
}

func newTlb(entries []TranslationLookAsideBufferEntry, capacity int, replacementAlgorithm string) *TranslationLookAsideBuffer {

	return &TranslationLookAsideBuffer{
		entries:              entries,
		capacity:             capacity,
		replacementAlgorithm: replacementAlgorithm,
	}
}

type TranslationLookAsideBuffer struct {
	entries              []TranslationLookAsideBufferEntry
	capacity             int
	replacementAlgorithm string
}

func (tlb *TranslationLookAsideBuffer) Translate(reqData *TranslateTlbData) (enum.TlbResult, string) {
	if shared.GetCpuConfig().TlbEntries == 0 {
		return enum.TlbMissResult, "" //TLB Miss
	}

	// agregar logica para que recorra la lista buscando la direccion y si la tiene devuelva TLB hit + direccion fisica, en caso que no TLB miss
	return enum.TlbHitResult, ""
}

func (tlb *TranslationLookAsideBuffer) receiveEntry(newEntry TranslationLookAsideBufferEntry) {
	// agregar method para recibir la direccion fisica desde mmu y con el replaceEntry agregarlo a la lista si es que esta completa
}

func (tlb *TranslationLookAsideBuffer) replaceEntry(newEntry TranslationLookAsideBufferEntry) {
	switch tlb.replacementAlgorithm {
	case "FIFO":
		tlb.replaceFIFO(newEntry)
		break
	case "LRU":
		tlb.replaceLRU(newEntry)
		break
	default:
		tlb.replaceFIFO(newEntry)
		break
	}
}

func (tlb *TranslationLookAsideBuffer) replaceLRU(newEntry TranslationLookAsideBufferEntry) {}

func (tlb *TranslationLookAsideBuffer) replaceFIFO(newEntry TranslationLookAsideBufferEntry) {}
