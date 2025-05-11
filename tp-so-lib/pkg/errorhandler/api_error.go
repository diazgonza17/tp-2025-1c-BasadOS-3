package errorhandler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type CauseList []any

// ApiError is the interface that defines the methods that an ApiError struct must implement in shipping-noa-library
type ApiError interface {
	Message() string
	Code() any
	Status() int
	Cause() CauseList
	Error() string
	Detail() string
	ErrorClass() string
}

// ApiErr is the struct that implements the ApiError interface
type ApiErr struct {
	ErrMessage string    `json:"message"`
	Err        string    `json:"error"`
	ErrStatus  int       `json:"status"`
	ErrCode    any       `json:"code,omitempty"`
	ErrCause   CauseList `json:"cause"`
	ErrClass   string    `json:"class,omitempty"`
}

func (c CauseList) ToString() string {
	return fmt.Sprint(c)
}

func (e *ApiErr) ErrorClass() string {
	return e.ErrClass
}

func (e *ApiErr) Code() any {
	return e.ErrCode
}

func (e *ApiErr) Error() string {
	bytes, _ := json.Marshal(e)
	return fmt.Sprintf(string(bytes))
}

func (e *ApiErr) Detail() string {
	return e.Err
}

func (e *ApiErr) Status() int {
	return e.ErrStatus
}

func (e *ApiErr) Cause() CauseList {
	return e.ErrCause
}

func (e *ApiErr) Message() string {
	return e.ErrMessage
}

func NewApiError(ctx context.Context, message, error, class string, status int, cause error) ApiError {
	return &ApiErr{ErrMessage: message, Err: error, ErrClass: class, ErrStatus: status, ErrCause: getCauseList(cause)}
}

func NewNotFoundApiError(ctx context.Context, entity, key, class string) ApiError {
	err := fmt.Errorf("unable to find entity with key %s", key)
	return &ApiErr{ErrMessage: "entityNotFoundErrorTitle", Err: entity, ErrClass: class, ErrStatus: http.StatusNotFound, ErrCause: getCauseList(err)}
}

func NewBadRequestApiError(ctx context.Context, message, class string, cause error) ApiError {
	return &ApiErr{ErrMessage: message, Err: "bad_request", ErrClass: class, ErrStatus: http.StatusBadRequest, ErrCause: getCauseList(cause)}
}

func NewInternalServerApiError(ctx context.Context, title, detail, class string, cause error) ApiError {
	return &ApiErr{ErrMessage: title, Err: detail, ErrClass: class, ErrStatus: http.StatusInternalServerError, ErrCause: getCauseList(cause)}
}

func NewApiErrorFromBytes(data []byte) (ApiError, error) {
	err := &ApiErr{}
	e := json.Unmarshal(data, err)
	return err, e
}

func NewServiceUnavailableError(ctx context.Context, message, class string, cause error) ApiError {
	return &ApiErr{ErrMessage: message, Err: "service_unavailable", ErrClass: class, ErrStatus: http.StatusServiceUnavailable, ErrCause: getCauseList(cause)}
}
