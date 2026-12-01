package lrrp

import (
	"time"

	"github.com/USA-RedDragon/dmrgo/v2"
	"github.com/USA-RedDragon/dmrgo/v2/internal/text"
)

// SubscriptionState is the state of a Subscription.
type SubscriptionState uint8

// The SubscriptionState values.
const (
	// SubscriptionConfigured is a subscription that wants no request to
	// be open: no request was sent.
	SubscriptionConfigured SubscriptionState = iota + 1
	// SubscriptionPending is a request that was sent and not answered.
	SubscriptionPending
	// SubscriptionAccepted is a request that the radio answered with an
	// accepted or temporary result, and that has sent no report yet.
	SubscriptionAccepted
	// SubscriptionReporting is a request whose reports come.
	SubscriptionReporting
	// SubscriptionStale is an accepted or reporting request whose last
	// sign of life is older than the stale period. Status returns it;
	// no event sets it.
	SubscriptionStale
	// SubscriptionStopping is a stop request that was sent and not
	// answered.
	SubscriptionStopping
	// SubscriptionStopped is a request that the radio stopped.
	SubscriptionStopped
	// SubscriptionStopFailed is a stop request that was answered with a
	// failure or not answered in time, so that the radio may still send
	// reports.
	SubscriptionStopFailed
	// SubscriptionFailed is a request that the radio refused or did not
	// answer in time.
	SubscriptionFailed
)

// String returns the name of s, such as "stop_failed", which
// ParseSubscriptionState reads. It allocates only for a value without a
// name.
func (s SubscriptionState) String() string {
	switch s {
	case SubscriptionConfigured:
		return "configured"
	case SubscriptionPending:
		return "pending"
	case SubscriptionAccepted:
		return "accepted"
	case SubscriptionReporting:
		return "reporting"
	case SubscriptionStale:
		return "stale"
	case SubscriptionStopping:
		return "stopping"
	case SubscriptionStopped:
		return "stopped"
	case SubscriptionStopFailed:
		return "stop_failed"
	case SubscriptionFailed:
		return "failed"
	}
	return "SubscriptionState(" + text.Int(int64(s)) + ")"
}

// ParseSubscriptionState returns the state that String names name for, and
// false for another name.
func ParseSubscriptionState(name string) (SubscriptionState, bool) {
	switch name {
	case "configured":
		return SubscriptionConfigured, true
	case "pending":
		return SubscriptionPending, true
	case "accepted":
		return SubscriptionAccepted, true
	case "reporting":
		return SubscriptionReporting, true
	case "stale":
		return SubscriptionStale, true
	case "stopping":
		return SubscriptionStopping, true
	case "stopped":
		return SubscriptionStopped, true
	case "stop_failed":
		return SubscriptionStopFailed, true
	case "failed":
		return SubscriptionFailed, true
	}
	return 0, false
}

// Open reports whether a request with this state may still send reports,
// so that its ID must be kept to stop it.
func (s SubscriptionState) Open() bool {
	switch s {
	case SubscriptionPending, SubscriptionAccepted, SubscriptionReporting, SubscriptionStale,
		SubscriptionStopping, SubscriptionStopFailed, SubscriptionFailed:
		return true
	case SubscriptionConfigured, SubscriptionStopped:
		return false
	}
	return false
}

// SubscriptionParams are the periods that Settle and Status apply.
type SubscriptionParams struct {
	// StaleIntervals is the number of intervals without a report or an
	// answer after which an accepted or reporting subscription is stale.
	// 0 turns the stale state off.
	StaleIntervals uint32
	// AnswerWait is how long a request or a stop request waits for its
	// answer. 0 means no limit.
	AnswerWait time.Duration
}

// Subscription is the state of one triggered location request that a
// server keeps with a radio: its ID, the interval and what the radio
// answered and reported. It holds no clock and does no I/O: each method
// takes the time of the event as a time.Duration of the caller's clock, which has no zone or calendar. The caller sends the messages and persists
// the fields, which are exported for that. A Subscription is not safe for
// concurrent use. The zero value is a subscription with no request.
type Subscription struct {
	// ID holds the request ID in its first IDLength octets.
	ID       [MaxRequestIDLength]byte
	IDLength uint8
	// Interval is the period that the request asked for.
	Interval time.Duration
	// State is the stored state, never SubscriptionStale. The zero value
	// is the state of a subscription with no request.
	State SubscriptionState
	// Result is the result code of the last answer that carried a code
	// other than an accepted one, when HasResult is set.
	Result    ResultCode
	HasResult bool
	// SentAt is the time of the last request or stop request that was
	// sent, AnsweredAt of the last accepted answer and ReportedAt of the
	// last report, each as the time of the caller's clock, such as the
	// time since the Unix epoch; each is 0 when there was none.
	SentAt, AnsweredAt, ReportedAt time.Duration
}

// RequestID returns the request ID. The slice is part of s: copy it to keep
// it past a change of s. It is empty for a subscription with no request.
func (s *Subscription) RequestID() []byte {
	if s == nil || int(s.IDLength) > len(s.ID) {
		return nil
	}
	return s.ID[:s.IDLength]
}

// Matches reports whether id is the request ID of s, as SameRequestID
// compares IDs.
func (s *Subscription) Matches(id []byte) bool {
	return SameRequestID(s.RequestID(), id)
}

// Start begins a request with ID id and period interval, sent at now, and
// forgets what the last request had: state, answers and reports. It
// returns ErrRequestID, and leaves s unchanged, for an id that is empty or
// longer than MaxRequestIDLength.
func (s *Subscription) Start(id []byte, interval time.Duration, now time.Duration) error {
	if s == nil {
		return dmrgo.ErrNilReceiver
	}
	if len(id) == 0 || len(id) > MaxRequestIDLength {
		return ErrRequestID
	}
	*s = Subscription{IDLength: uint8(len(id)), Interval: interval, State: SubscriptionPending, SentAt: now} //nolint:gosec // at most MaxRequestIDLength
	copy(s.ID[:], id)
	return nil
}

// Resend notes that the same request was sent again at now, as the
// radio may not have got it. A failed request is pending again; the others
// keep their state, for the radio answers a request that it already runs
// with a duplicate result, which Answer takes as accepted. It returns false
// and changes nothing for a subscription that has no request or that is
// stopping, stopped or failed to stop: start a new request with Start
// after a stop.
func (s *Subscription) Resend(now time.Duration) bool {
	if s == nil {
		return false
	}
	switch s.State {
	case SubscriptionPending, SubscriptionAccepted, SubscriptionReporting:
	case SubscriptionFailed:
		s.State, s.Result, s.HasResult = SubscriptionPending, 0, false
	default:
		return false
	}
	s.SentAt = now
	return true
}

// Answer takes the result of the answer to the request, for a Triggered
// Answer that matches the ID, and returns whether it changed s. A result in
// ResultAccepted makes the request accepted, or reporting after a report;
// one in ResultTemporary does the same and keeps the code in Result, for
// the radio has no fix yet; any other result makes the request failed.
// Answers to a request that is stopping, stopped or has no request change
// nothing.
func (s *Subscription) Answer(code ResultCode, now time.Duration) bool {
	if s == nil {
		return false
	}
	switch s.State {
	case SubscriptionPending, SubscriptionAccepted, SubscriptionReporting, SubscriptionFailed:
	default:
		return false
	}
	if code.Class() == ResultFatal {
		s.State, s.Result, s.HasResult = SubscriptionFailed, code, true
		return true
	}
	s.AnsweredAt = now
	s.State = SubscriptionAccepted
	if s.ReportedAt != 0 {
		s.State = SubscriptionReporting
	}
	s.Result, s.HasResult = code, code.Class() == ResultTemporary
	return true
}

// Report notes a report of the request at now, and returns whether it
// changed s. A report of a request that is stopping, stopped or has no
// request changes nothing: the caller stops such a radio again.
func (s *Subscription) Report(now time.Duration) bool {
	if s == nil {
		return false
	}
	switch s.State {
	case SubscriptionPending, SubscriptionAccepted, SubscriptionReporting, SubscriptionFailed:
	default:
		return false
	}
	s.State, s.ReportedAt, s.Result, s.HasResult = SubscriptionReporting, now, 0, false
	return true
}

// StopSent notes that a stop request for the request was sent at now. It
// returns false for a subscription with no request.
func (s *Subscription) StopSent(now time.Duration) bool {
	if s == nil {
		return false
	}
	if s.IDLength == 0 {
		return false
	}
	s.State, s.SentAt, s.Result, s.HasResult = SubscriptionStopping, now, 0, false
	return true
}

// StopAnswer takes the result of a Stop Answer that matches the ID, and
// returns whether it changed s. ResultSuccess makes the request stopped;
// any other code makes the stop failed. An answer to a subscription that is
// not stopping or failed to stop changes nothing.
func (s *Subscription) StopAnswer(code ResultCode, _ time.Duration) bool {
	if s == nil {
		return false
	}
	if s.State != SubscriptionStopping && s.State != SubscriptionStopFailed {
		return false
	}
	if code == ResultSuccess {
		s.State, s.Result, s.HasResult = SubscriptionStopped, 0, false
		return true
	}
	s.State, s.Result, s.HasResult = SubscriptionStopFailed, code, true
	return true
}

// Settle ends the wait for an answer that is older than p.AnswerWait at
// now: a pending request fails and a stop request is a stop that failed. It
// returns whether it changed s.
func (s *Subscription) Settle(now time.Duration, p SubscriptionParams) bool {
	if s == nil {
		return false
	}
	if p.AnswerWait <= 0 || now-s.SentAt < p.AnswerWait {
		return false
	}
	switch s.State {
	case SubscriptionPending:
		s.State = SubscriptionFailed
	case SubscriptionStopping:
		s.State = SubscriptionStopFailed
	default:
		return false
	}
	return true
}

// Status returns the state of s at now: its State after Settle, and
// SubscriptionStale for an accepted or reporting subscription whose last
// answer or report is p.StaleIntervals intervals old, at least one second
// each. It does not change s.
func (s *Subscription) Status(now time.Duration, p SubscriptionParams) SubscriptionState {
	if s == nil {
		return 0
	}
	c := *s
	c.Settle(now, p)
	if (c.State != SubscriptionAccepted && c.State != SubscriptionReporting) || p.StaleIntervals == 0 {
		return c.State
	}
	last := c.AnsweredAt
	if c.ReportedAt > last {
		last = c.ReportedAt
	}
	if now-last >= time.Duration(p.StaleIntervals)*max(c.Interval, time.Second) {
		return SubscriptionStale
	}
	return c.State
}
