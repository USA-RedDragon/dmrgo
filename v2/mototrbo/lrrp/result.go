package lrrp

import "github.com/USA-RedDragon/dmrgo/v2/internal/text"

// ResultClass tells what a ResultCode means for the request that it
// answers.
type ResultClass uint8

// The ResultClass values.
const (
	// ResultFatal is a result that ends the request: the radio refused
	// it or cannot process it. It is the class of every code that is not
	// named below.
	ResultFatal ResultClass = iota
	// ResultAccepted is a result of a request that the radio runs.
	ResultAccepted
	// ResultTemporary is a result of a request that the radio runs, or
	// will run, but that has no position yet because the GPS receiver
	// has no fix. The request stays open: reports follow when the radio
	// has a fix.
	ResultTemporary
)

// String returns the name of c. It allocates only for a value without a
// name.
func (c ResultClass) String() string {
	switch c {
	case ResultFatal:
		return "Fatal"
	case ResultAccepted:
		return "Accepted"
	case ResultTemporary:
		return "Temporary"
	}
	return "ResultClass(" + text.Int(int64(c)) + ")"
}

// Class returns the class of r as the answer to a request that the sender
// sent. ResultSuccess is accepted. ResultDuplicateRequest is accepted
// too: the radio already runs a request with this ID, such as the one that
// the sender sent before, so an answer with it to a request that was sent
// again means that the trigger is active. ResultNoGPS and
// ResultGPSInitializing are temporary. Every other code, such as
// ResultInvalidCommand, is fatal.
//
// The class of ResultDuplicateRequest holds only for the answer to a
// request that the sender sent again with the same ID. A radio that
// answers a request with a new ID so, runs another request with it, and
// the sender should use another ID.
func (r ResultCode) Class() ResultClass {
	if r == ResultSuccess || r == ResultDuplicateRequest {
		return ResultAccepted
	}
	if r == ResultNoGPS || r == ResultGPSInitializing {
		return ResultTemporary
	}
	return ResultFatal
}

// Accepted reports whether r is in class ResultAccepted.
func (r ResultCode) Accepted() bool { return r.Class() == ResultAccepted }

// Temporary reports whether r is in class ResultTemporary.
func (r ResultCode) Temporary() bool { return r.Class() == ResultTemporary }

// Outcome returns the result of the request that the report or answer
// carries and true: the Result, else the code of the Error, else
// ResultSuccess for a report with the Success token. It returns false for
// a report with none of them, such as a position that a trigger sent.
func (r *Report) Outcome() (ResultCode, bool) {
	switch {
	case r == nil:
		return 0, false
	case r.HasResult:
		return r.Result, true
	case r.HasError:
		return r.Error.Code, true
	case r.Success:
		return ResultSuccess, true
	}
	return 0, false
}
