package enum

import (
	"fmt"
)

type Syscall struct {
	Value string
}

var (
	DumpMemorySyscall = Syscall{"DUMP_MEMORY"}
	IOSyscall         = Syscall{"IO"}
	ExitSyscall       = Syscall{"EXIT"}
	InitProcSyscall   = Syscall{"INIT_PROC"}
)

func (syscall *Syscall) String() string {
	return syscall.Value
}

func (syscall *Syscall) Parse(data string) error {
	logicalOperator := Syscall{data}

	if err := logicalOperator.IsValid(); err != nil {
		return err
	}

	*syscall = logicalOperator
	return nil
}

func (syscall *Syscall) IsValid() error {
	switch *syscall {
	case DumpMemorySyscall, IOSyscall, ExitSyscall:
		return nil
	default:
		return fmt.Errorf("invalid syscall: %s", *syscall)
	}
}
