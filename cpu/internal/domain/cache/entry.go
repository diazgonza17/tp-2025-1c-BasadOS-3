package cache

import "time"

type PageCacheEntry struct {
	PID         int
	PageNumber  int
	FrameNumber int
	Data        []string
	useBit      bool
	modifiedBit bool
	LeastUsed   time.Time
	Inserted    time.Time
}

func (entry *PageCacheEntry) Update(content string, offset int) {
	entry.Data[offset] = content
	entry.modifiedBit = true
	entry.LeastUsed = time.Now()
}
