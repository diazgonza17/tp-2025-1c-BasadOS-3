package cache

import "time"

type PageCacheEntry struct {
	PID         int
	PageNumber  int
	FrameNumber int
	Data        []string //todo: quitar la lista y que sea solo string
	UseBit      bool
	ModifiedBit bool
	LeastUsed   time.Time
	Inserted    time.Time
}

func (entry *PageCacheEntry) Update(content string, offset int) {
	entry.Data[offset] = content
	entry.ModifiedBit = true
	entry.LeastUsed = time.Now()
}
