package enum

import "fmt"

type SchedulerAlgorithm struct {
	Value string
}

var (
	FifoAlgorithm               = SchedulerAlgorithm{Value: "FIFO"}
	SpfAlgorithm                = SchedulerAlgorithm{Value: "SPF"}
	SjfWithEvictionAlgorithm    = SchedulerAlgorithm{Value: "SJFWithEviction"}
	SjfWithoutEvictionAlgorithm = SchedulerAlgorithm{Value: "SJFWithoutEviction"}
)

func (algorithm *SchedulerAlgorithm) String() string {
	return algorithm.Value
}

func (algorithm *SchedulerAlgorithm) Parse(data string) error {
	logicalOperator := SchedulerAlgorithm{data}

	if err := logicalOperator.IsValid(); err != nil {
		return err
	}

	*algorithm = logicalOperator
	return nil
}

func (algorithm *SchedulerAlgorithm) IsValid() error {
	switch *algorithm {
	case FifoAlgorithm, SjfWithEvictionAlgorithm, SjfWithoutEvictionAlgorithm:
		return nil
	default:
		return fmt.Errorf("invalid scheduler algorithm: %s", *algorithm)
	}
}
