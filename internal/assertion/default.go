package assertion

import (
	"errors"
	"fmt"
)

type defaultAssertionEngine struct{}

func (d *defaultAssertionEngine) AssertFailed(message string) error {
	return errors.New(message)
}
func (d *defaultAssertionEngine) EqualsFailed(expected, actual any, message string) error {
	return fmt.Errorf("Assertion failed: equals: %s\nExpected: %v\nActual: %v", message, expected, actual)
}
func (d *defaultAssertionEngine) UnequalsFailed(expected, actual any, message string) error {
	return fmt.Errorf("Assertion failed: unequals: %s\nExpected: %v\nActual: %v", message, expected, actual)
}
func (d *defaultAssertionEngine) NilFailed(value any, message string) error {
	return fmt.Errorf("Assertion failed: nil: %s\nValue: %v", message, value)
}
func (d *defaultAssertionEngine) NotNilFailed(value any, message string) error {
	return fmt.Errorf("Assertion failed: not nil: %s\nValue: %v", message, value)
}
func (d *defaultAssertionEngine) Error(err error, message string) error {
	return fmt.Errorf("Assertion failed: error: %s\nError: %w", message, err)
}
