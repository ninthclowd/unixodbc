package odbc

import (
	"errors"
	"fmt"
)

type DiagRec struct {
	State     string
	ErrorCode int
	Message   string
}

type Error struct {
	dr *DiagRec
}

func (e *Error) State() string {
	return e.dr.State
}

func (e *Error) ErrorCode() int {
	return e.dr.ErrorCode
}

func (e *Error) Message() string {
	return e.dr.Message
}

func (e *Error) Error() string {
	message := fmt.Sprintf("[%s:%d]", e.dr.State, e.dr.ErrorCode)
	if e.dr.Message != "" {
		message += " " + e.dr.Message
	}
	return message
}

func diagRecordsToError(records []*DiagRec) error {
	if len(records) == 0 {
		return nil
	}
	errs := make([]error, len(records))
	for i, d := range records {
		errs[i] = &Error{dr: d}
	}
	return errors.Join(errs...)
}
