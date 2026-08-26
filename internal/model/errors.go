package model

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidID       = errors.New("pickline: invalid identifier")
	ErrNotFound        = errors.New("pickline: entity not found")
	ErrConflict        = errors.New("pickline: state conflict")
	ErrInterlock       = errors.New("pickline: interlock denied")
	ErrMoistureHold    = errors.New("pickline: moisture hold active")
	ErrAirflowSetpoint = errors.New("pickline: airflow setpoint violation")
	ErrFanFault        = errors.New("pickline: fan fault")
	ErrScheduleEmpty   = errors.New("pickline: schedule empty")
	ErrGradient        = errors.New("pickline: moisture gradient violation")
	ErrAcidDrift   = errors.New("pickline: moisture drift exceeded")
	ErrAcidTrip    = errors.New("pickline: heat overtemperature")
	ErrRinseHold    = errors.New("pickline: gradient hold not satisfied")
	ErrContextCanceled = errors.New("pickline: operation canceled")
)

type DomainError struct {
	Op   string
	Code string
	Err  error
}

func (e *DomainError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Err != nil {
		return fmt.Sprintf("pickline %s [%s]: %v", e.Op, e.Code, e.Err)
	}
	return fmt.Sprintf("pickline %s [%s]", e.Op, e.Code)
}

func (e *DomainError) Unwrap() error { return e.Err }

func Wrap(op, code string, err error) error {
	if err == nil {
		return nil
	}
	return &DomainError{Op: op, Code: code, Err: err}
}

func Is(err, target error) bool   { return errors.Is(err, target) }
func As(err error, target any) bool { return errors.As(err, target) }
