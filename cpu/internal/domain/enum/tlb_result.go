package enum

import "fmt"

type TlbResult struct {
	Value string
}

var (
	TlbMissResult = TlbResult{"TLB_MISS"}
	TlbHitResult  = TlbResult{"TLB_HIT"}
)

func (tlbResult *TlbResult) String() string {
	return tlbResult.Value
}

func (tlbResult *TlbResult) Parse(data string) error {
	logicalOperator := TlbResult{data}

	if err := logicalOperator.IsValid(); err != nil {
		return err
	}

	*tlbResult = logicalOperator
	return nil
}

func (tlbResult *TlbResult) IsValid() error {
	switch *tlbResult {
	case TlbMissResult, TlbHitResult:
		return nil
	default:
		return fmt.Errorf("invalid tlb result: %s", *tlbResult)
	}
}
