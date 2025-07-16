package enum

import (
	"fmt"
)

type ProcessStatus struct {
	Value string
}

var (
	ProcessStatusNew              = ProcessStatus{"NEW"}
	ProcessStatusReady            = ProcessStatus{"READY"}
	ProcessStatusExec             = ProcessStatus{"EXEC"}
	ProcessStatusExit             = ProcessStatus{"EXIT"}
	ProcessStatusBlocked          = ProcessStatus{"BLOCKED"}
	ProcessStatusSuspendedBlocked = ProcessStatus{"SUSPENDED_BLOCKED"}
	ProcessStatusSuspendedReady   = ProcessStatus{"SUSPENDED_READY"}
)

func (ps *ProcessStatus) String() string {
	return ps.Value
}

func (ps *ProcessStatus) Parse(data string) error {
	logicalOperator := ProcessStatus{data}

	if err := logicalOperator.IsValid(); err != nil {
		return err
	}

	*ps = logicalOperator
	return nil
}

func (ps *ProcessStatus) IsValid() error {
	switch *ps {
	case ProcessStatusNew, ProcessStatusReady, ProcessStatusExec, ProcessStatusExit, ProcessStatusBlocked, ProcessStatusSuspendedBlocked, ProcessStatusSuspendedReady:
		return nil
	default:
		return fmt.Errorf("invalid process status: %s", *ps)
	}
}
