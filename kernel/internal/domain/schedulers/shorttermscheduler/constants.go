package shorttermscheduler

import "time"

const (
	defaultInterruptConfirmationTimeOut = 5 * time.Second
	defaultCooldownDuration             = 500 * time.Millisecond // Cooldown de 500ms entre desalojos
)
