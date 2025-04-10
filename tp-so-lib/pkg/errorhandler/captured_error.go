package errorhandler

import (
	"fmt"
)

type cause struct {
	CapturedError string `json:"captured_error"`
}

func getCauseList(capturedError error) CauseList {
	if capturedError == nil {
		return CauseList{}
	}

	errorCause := cause{
		CapturedError: fmt.Sprintf("%T: %s", capturedError, capturedError.Error()),
	}
	return CauseList{
		errorCause,
	}
}
