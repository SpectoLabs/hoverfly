package lx

import (
	"encoding/json"
	"fmt"
)

// Lazy defers evaluation of a value until a handler renders it. It implements
// fmt.Stringer and json.Marshaler, so text and JSON output both work. The zero
// value renders as an empty string and marshals as null.
type Lazy struct {
	fn func() any
}

// NewLazy wraps fn so it runs only when the value is rendered. Generic helpers
// such as ll.Lazy wrap typed functions around it.
func NewLazy(fn func() any) Lazy {
	return Lazy{fn: fn}
}

// String implements fmt.Stringer and evaluates the wrapped function.
func (v Lazy) String() string {
	if v.fn == nil {
		return ""
	}
	return fmt.Sprint(v.fn())
}

// MarshalJSON implements json.Marshaler so lazy values survive JSON handlers.
func (v Lazy) MarshalJSON() ([]byte, error) {
	if v.fn == nil {
		return []byte("null"), nil
	}
	return json.Marshal(v.fn())
}
