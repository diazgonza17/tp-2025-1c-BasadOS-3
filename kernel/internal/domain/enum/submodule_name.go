package enum

import (
	"fmt"
)

type SubmoduleName struct {
	Value string
}

var (
	SubModuleLongTermScheduler   = SubmoduleName{"LongTermScheduler"}
	SubModuleMiddleTermScheduler = SubmoduleName{"MiddleTermScheduler"}
	SubModuleShortTermScheduler  = SubmoduleName{"ShortTermScheduler"}
	SubModuleMiddleTermMonitor   = SubmoduleName{"MiddleTermMonitor"}
)

func (sm *SubmoduleName) String() string {
	return sm.Value
}

func (sm *SubmoduleName) Parse(data string) error {
	logicalOperator := SubmoduleName{data}

	if err := logicalOperator.IsValid(); err != nil {
		return err
	}

	*sm = logicalOperator
	return nil
}

func (sm *SubmoduleName) IsValid() error {
	switch *sm {
	case SubModuleLongTermScheduler, SubModuleMiddleTermScheduler, SubModuleShortTermScheduler:
		return nil
	default:
		return fmt.Errorf("invalid submodule name: %s", *sm)
	}
}
