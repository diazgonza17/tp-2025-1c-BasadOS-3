package tlb

import (
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/enum"
	"strings"
)

func TranslationLookAsideBufferFactory() *TranslationLookAsideBuffer {
	return newTlb()
}

func newTlb() *TranslationLookAsideBuffer {
	config := shared.GetCpuConfig()

	return &TranslationLookAsideBuffer{
		entries:     make([]TranslationLookAsideBufferEntry, 0, config.TlbEntries),
		capacity:    config.TlbEntries,
		replacement: strings.ToUpper(config.TlbReplacement),
	}
}

type TranslationLookAsideBuffer struct {
	entries     []TranslationLookAsideBufferEntry
	capacity    int
	replacement string
}

func (tlb *TranslationLookAsideBuffer) Translate(logicalDirection int) (enum.TlbResult, string) {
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
	switch tlb.replacement {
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
