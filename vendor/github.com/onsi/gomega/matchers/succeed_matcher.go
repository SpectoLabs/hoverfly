package matchers

import (
	"errors"
	"fmt"

	"github.com/onsi/gomega/format"
)

type formattedGomegaError interface {
	FormattedGomegaError() string
}

type SucceedMatcher struct {
}

func notAnErrorMessage(actual any) string {
	return fmt.Sprintf("Expected an error-type.  Got:\n%s", format.Object(actual, 1))
}

func (matcher *SucceedMatcher) Match(actual any) (success bool, err error) {
	// is purely nil?
	if actual == nil {
		return true, nil
	}

	// must be an 'error' type
	if !isError(actual) {
		return false, errors.New(notAnErrorMessage(actual))
	}

	// must be nil (or a pointer to a nil)
	return isNil(actual), nil
}

func (matcher *SucceedMatcher) FailureMessage(actual any) (message string) {
	var fgErr formattedGomegaError
	if err, ok := actual.(error); ok && errors.As(err, &fgErr) {
		return fgErr.FormattedGomegaError()
	}
	if actual != nil && !isError(actual) {
		return notAnErrorMessage(actual)
	}
	return fmt.Sprintf("Expected success, but got an error:\n%s", format.Object(actual, 1))
}

func (matcher *SucceedMatcher) NegatedFailureMessage(actual any) (message string) {
	return "Expected failure, but got no error."
}
