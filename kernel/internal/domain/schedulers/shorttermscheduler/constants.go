package shorttermscheduler

import "time"

const (
	defaultInterruptConfirmationTimeOut = 5 * time.Second
	defaultCooldownDuration             = 500 * time.Millisecond // Cooldown de 500ms entre desalojos
	interruptionThreshold               = 0.1                    // Threshold de estimaciones para saber si vale o no la pena desalojar (al menos 10% mejor)
	ioOperationTimeout                  = 30 * time.Second       // Timeout para operaciones de IO - proceso pasa a EXIT si no responde
)
