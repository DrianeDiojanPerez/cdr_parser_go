package domain

import "fmt"

type DatabaseUnreachableError struct {
	Text string
}

func (e *DatabaseUnreachableError) Error() string {
	return e.Text
}

type DatabaseRefusedError struct {
	Text string
}

func (e *DatabaseRefusedError) Error() string {
	return e.Text
}

type StorageError struct {
	Action string
	Path   string
	Err    error
}

func NewStorageError(action, path string, err error) *StorageError {
	return &StorageError{Action: action, Path: path, Err: err}
}

func (e *StorageError) Error() string {
	return fmt.Sprintf("cannot %s %s: %v", e.Action, e.Path, e.Err)
}

func (e *StorageError) Unwrap() error {
	return e.Err
}

type NotifierError struct {
	Err error
}

func (e *NotifierError) Error() string {
	return e.Err.Error()
}

func (e *NotifierError) Unwrap() error {
	return e.Err
}

type InvalidTableNameError struct {
	Table string
}

func (e *InvalidTableNameError) Error() string {
	return fmt.Sprintf("table name %q may only hold letters, digits and _", e.Table)
}
