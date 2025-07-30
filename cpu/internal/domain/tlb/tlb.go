package tlb

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/enum"
	"strings"
	"time"
)

type RetrieveFrameTlbData struct {
	Pid        int
	PageNumber int
}

func TranslationLookAsideBufferFactory() *TranslationLookAsideBuffer {
	config := shared.GetCpuConfig()

	entries := make([]*TranslationLookAsideBufferEntry, 0, config.TlbEntries)
	capacity := config.TlbEntries
	replacement := strings.ToUpper(config.TlbReplacement)

	return newTlb(entries, capacity, replacement)
}

func newTlb(entries []*TranslationLookAsideBufferEntry, capacity int, replacement string) *TranslationLookAsideBuffer {

	return &TranslationLookAsideBuffer{
		entries:              entries,
		capacity:             capacity,
		replacementAlgorithm: replacement,
	}
}

type TranslationLookAsideBuffer struct {
	entries              []*TranslationLookAsideBufferEntry
	capacity             int
	replacementAlgorithm string
}

func (tlb *TranslationLookAsideBuffer) RetrieveFrame(reqData *RetrieveFrameTlbData) (enum.TlbResult, int) {
	if tlb.isDisabled() {
		shared.Logger().Info(
			fmt.Sprintf("## PID: %d - TLB Miss - Pagina: %d", reqData.Pid, reqData.PageNumber),
		)
		return enum.TlbMissResult, 0
	}

	for i := range tlb.entries {
		if tlb.entries[i] == nil {
			continue
		}

		entry := tlb.entries[i]
		if (*entry).PID == reqData.Pid && (*entry).PageNumber == reqData.PageNumber {
			shared.Logger().Info(
				fmt.Sprintf("## PID: %d - TLB Hit - Pagina: %d", (*entry).PID, (*entry).PageNumber),
			)
			(*entry).LeastUsed = time.Now()
			return enum.TlbHitResult, (*entry).FrameNumber
		}
	}

	shared.Logger().Info(
		fmt.Sprintf("## PID: %d - TLB Miss - Pagina: %d", reqData.Pid, reqData.PageNumber),
	)
	return enum.TlbMissResult, 0
}

func (tlb *TranslationLookAsideBuffer) hasSpace() bool {
	count := 0
	for i := range tlb.entries {
		if tlb.entries[i] != nil {
			count++
			if count >= tlb.capacity {
				return false
			}
		}
	}
	return true
}

func (tlb *TranslationLookAsideBuffer) ReceiveEntry(newEntry *TranslationLookAsideBufferEntry) {
	if tlb.hasSpace() {
		tlb.entries = append(tlb.entries, newEntry)
	} else {
		tlb.replaceEntry(newEntry)
	}
}

func (tlb *TranslationLookAsideBuffer) replaceEntry(newEntry *TranslationLookAsideBufferEntry) {
	if tlb.isDisabled() {
		return
	}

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

func (tlb *TranslationLookAsideBuffer) replaceLRU(newEntry *TranslationLookAsideBufferEntry) {
	var lruIndex int
	var oldest time.Time

	if tlb.entries[0] != nil {
		oldest = tlb.entries[0].LeastUsed
	}

	for i, entry := range tlb.entries {
		if entry == nil {
			continue
		}

		if entry.LeastUsed.Before(oldest) {
			oldest = entry.LeastUsed
			lruIndex = i
		}
	}
	tlb.entries[lruIndex] = newEntry
}

func (tlb *TranslationLookAsideBuffer) replaceFIFO(newEntry *TranslationLookAsideBufferEntry) {
	tlb.entries = append(tlb.entries[1:], newEntry)
}

func (tlb *TranslationLookAsideBuffer) isDisabled() bool {
	return shared.GetCpuConfig().TlbEntries <= 0
}

func (tlb *TranslationLookAsideBuffer) FlushByPID(pid int) {
	validEntries := make([]*TranslationLookAsideBufferEntry, 0, tlb.capacity)

	for _, entry := range tlb.entries {
		if entry != nil && entry.PID != pid {
			validEntries = append(validEntries, entry)
		}
	}

	tlb.entries = validEntries
}
