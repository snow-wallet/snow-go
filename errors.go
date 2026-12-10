package snow

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Code is a Snow API response code. The constants (CodeOK, CodeAuthFailed,
// …) are generated from the API's specification.
type Code int

// CodeUnknown marks a response that carried no Snow response code, such as
// an error page from a proxy in between.
const CodeUnknown Code = -1

// String is the code's name in the API reference ("auth_failed"), or its
// number for a code newer than this client.
func (c Code) String() string {
	if n, ok := codeNames[c]; ok {
		return n
	}
	if c == CodeUnknown {
		return "unknown"
	}
	return fmt.Sprintf("code_%d", int(c))
}

// Error is a response that was not a success.
type Error struct {
	// Code is Snow's response code; Message its error text.
	Code    Code
	Message string
	// Status is the HTTP status.
	Status int
	// RequestID identifies the request to Snow's support.
	RequestID string
	// Data is what the response carried beside the error, if anything:
	// with CodeNoRoute, a SwapQuote without offers, saying why each
	// provider has none.
	Data json.RawMessage
}

func (e *Error) Error() string {
	s := fmt.Sprintf("snow: %s (%d): %s", e.Code, int(e.Code), e.Message)
	if e.RequestID != "" {
		s += " [request " + e.RequestID + "]"
	}
	return s
}

// Is lets errors.Is match an *Error against a Code:
//
//	errors.Is(err, snow.CodeRateLimited)
func (e *Error) Is(target error) bool {
	c, ok := target.(Code)
	return ok && c == e.Code
}

// Error makes a Code usable as an errors.Is target.
func (c Code) Error() string { return c.String() }

// CodeOf is the response code err carries, or CodeUnknown if err is not a
// Snow API error.
func CodeOf(err error) Code {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return CodeUnknown
}
