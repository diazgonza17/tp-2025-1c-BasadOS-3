package tlb

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/enum"
	"strings"
)

type RetrieveFrameTlbData struct {
	Pid        int
	PageNumber int
}

func TranslationLookAsideBufferFactory() *TranslationLookAsideBuffer {
	config := shared.GetCpuConfig()

	entries := make([]TranslationLookAsideBufferEntry, 0, config.TlbEntries)
	capacity := config.TlbEntries
	replacement := strings.ToUpper(config.TlbReplacement)

	return newTlb(entries, capacity, replacement)
}

func newTlb(entries []TranslationLookAsideBufferEntry, capacity int, replacement string) *TranslationLookAsideBuffer {

	return &TranslationLookAsideBuffer{
		entries:              entries,
		capacity:             capacity,
		replacementAlgorithm: replacement,
	}
}

type TranslationLookAsideBuffer struct {
	entries              []TranslationLookAsideBufferEntry
	capacity             int
	replacementAlgorithm string
}

func (tlb *TranslationLookAsideBuffer) RetrieveFrame(reqData *RetrieveFrameTlbData) (enum.TlbResult, int) {
	if shared.GetCpuConfig().TlbEntries == 0 {
		return enum.TlbMissResult, 0
	}

	for i := range tlb.entries {
		entry := &tlb.entries[i]
		if entry.PID == reqData.Pid && entry.PageNumber == reqData.PageNumber {
			shared.Logger().Info(
				fmt.Sprintf("## PID: %d - TLB Hit - Pagina: %d", entry.PID, entry.PageNumber),
			)
			return enum.TlbHitResult, entry.FrameNumber
		}
	}

	shared.Logger().Info(
		fmt.Sprintf("## PID: %d - TLB Miss - Pagina: %d", reqData.Pid, reqData.PageNumber),
	)

	return enum.TlbHitResult, 0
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
