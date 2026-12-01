package lrrp_test

import (
	"errors"
	"testing"
	"time"

	"github.com/USA-RedDragon/dmrgo/v2"
	"github.com/USA-RedDragon/dmrgo/v2/mototrbo/lrrp"
)

var (
	t0     = 1_790_000_000 * time.Second
	params = lrrp.SubscriptionParams{StaleIntervals: 3, AnswerWait: time.Minute}
)

func started(t *testing.T) *lrrp.Subscription {
	t.Helper()
	s := new(lrrp.Subscription)
	if err := s.Start([]byte{0, 0, 0, 7}, 60*time.Second, t0); err != nil {
		t.Fatal(err)
	}
	return s
}

func wantState(t *testing.T, s *lrrp.Subscription, now time.Duration, want lrrp.SubscriptionState) {
	t.Helper()
	if got := s.Status(now, params); got != want {
		t.Errorf("at +%s: %s, want %s (%+v)", now-t0, got, want, s)
	}
}

func TestSubscriptionLifecycle(t *testing.T) {
	t.Parallel()

	s := started(t)
	wantState(t, s, t0, lrrp.SubscriptionPending)
	if !s.Matches([]byte{7}) || s.Matches([]byte{8}) || len(s.RequestID()) != 4 {
		t.Errorf("ID %x", s.RequestID())
	}
	if !s.Answer(lrrp.ResultSuccess, (t0 + time.Second)) {
		t.Fatal("answer ignored")
	}
	wantState(t, s, (t0 + time.Second), lrrp.SubscriptionAccepted)
	if !s.Report((t0 + 20*time.Second)) {
		t.Fatal("report ignored")
	}
	wantState(t, s, (t0 + 30*time.Second), lrrp.SubscriptionReporting)
	wantState(t, s, (t0 + 20*time.Second + 179*time.Second), lrrp.SubscriptionReporting)
	wantState(t, s, (t0 + 20*time.Second + 180*time.Second), lrrp.SubscriptionStale)
	if !s.Report((t0 + time.Hour)) {
		t.Fatal("late report ignored")
	}
	wantState(t, s, (t0 + time.Hour), lrrp.SubscriptionReporting)
	if !s.StopSent((t0 + time.Hour + time.Second)) {
		t.Fatal("stop")
	}
	wantState(t, s, (t0 + time.Hour + 2*time.Second), lrrp.SubscriptionStopping)
	if s.Report((t0 + time.Hour + 3*time.Second)) {
		t.Error("a report changed a stopping subscription")
	}
	if s.Answer(lrrp.ResultSuccess, (t0 + time.Hour + 3*time.Second)) {
		t.Error("a triggered answer changed a stopping subscription")
	}
	if !s.StopAnswer(lrrp.ResultSuccess, (t0 + time.Hour + 4*time.Second)) {
		t.Fatal("stop answer")
	}
	wantState(t, s, (t0 + 2*time.Hour), lrrp.SubscriptionStopped)
	if s.Resend(t0) {
		t.Error("a stopped subscription was resent")
	}
}

func TestSubscriptionDuplicateAnswerIsAccepted(t *testing.T) {
	t.Parallel()

	s := started(t)
	s.Answer(lrrp.ResultSuccess, (t0 + time.Second))
	s.Report((t0 + 5*time.Second))
	if !s.Resend((t0 + time.Minute)) {
		t.Fatal("resend")
	}
	wantState(t, s, (t0 + time.Minute), lrrp.SubscriptionReporting)
	s.Answer(lrrp.ResultDuplicateRequest, (t0 + time.Minute + time.Second))
	if st := s.Status((t0 + time.Minute + time.Second), params); st != lrrp.SubscriptionReporting || s.HasResult {
		t.Errorf("duplicate answer: %s %+v", st, s)
	}
	f := started(t)
	f.Answer(lrrp.ResultDuplicateRequest, (t0 + time.Second))
	wantState(t, f, (t0 + time.Second), lrrp.SubscriptionAccepted)
}

func TestSubscriptionTemporaryResult(t *testing.T) {
	t.Parallel()

	for _, code := range []lrrp.ResultCode{lrrp.ResultNoGPS, lrrp.ResultGPSInitializing} {
		s := started(t)
		s.Answer(code, (t0 + time.Second))
		wantState(t, s, (t0 + 2*time.Second), lrrp.SubscriptionAccepted)
		if !s.HasResult || s.Result != code {
			t.Errorf("%s: result %v %s", code, s.HasResult, s.Result)
		}
		s.Report((t0 + 10*time.Second))
		if s.HasResult {
			t.Errorf("%s: result kept after a report", code)
		}
		wantState(t, s, (t0 + 11*time.Second), lrrp.SubscriptionReporting)
	}
}

func TestSubscriptionFatalResult(t *testing.T) {
	t.Parallel()

	s := started(t)
	s.Answer(lrrp.ResultInvalidCommand, (t0 + time.Second))
	wantState(t, s, (t0 + time.Second), lrrp.SubscriptionFailed)
	if !s.HasResult || s.Result != lrrp.ResultInvalidCommand {
		t.Errorf("result %+v", s)
	}
	if !s.Resend((t0 + time.Minute)) {
		t.Fatal("a failed subscription cannot be resent")
	}
	wantState(t, s, (t0 + time.Minute), lrrp.SubscriptionPending)
	if s.HasResult {
		t.Error("result kept after a resend")
	}
}

func TestSubscriptionAnswerTimeouts(t *testing.T) {
	t.Parallel()

	s := started(t)
	wantState(t, s, (t0 + 59*time.Second), lrrp.SubscriptionPending)
	wantState(t, s, (t0 + time.Minute), lrrp.SubscriptionFailed)
	if s.State != lrrp.SubscriptionPending {
		t.Error("Status changed the subscription")
	}
	if !s.Settle((t0+time.Minute), params) || s.State != lrrp.SubscriptionFailed || s.Settle((t0+time.Hour), params) {
		t.Errorf("settle %+v", s)
	}
	s.Resend((t0 + 2*time.Minute))
	s.Answer(lrrp.ResultSuccess, (t0 + 2*time.Minute + time.Second))
	s.StopSent((t0 + 3*time.Minute))
	wantState(t, s, (t0 + 3*time.Minute + 59*time.Second), lrrp.SubscriptionStopping)
	wantState(t, s, (t0 + 4*time.Minute), lrrp.SubscriptionStopFailed)
	s.Settle((t0 + 4*time.Minute), params)
	if !s.StopAnswer(lrrp.ResultSuccess, (t0+5*time.Minute)) || s.State != lrrp.SubscriptionStopped {
		t.Errorf("a late stop answer: %+v", s)
	}
}

func TestSubscriptionStopFailure(t *testing.T) {
	t.Parallel()

	s := started(t)
	s.Answer(lrrp.ResultSuccess, t0)
	s.StopSent((t0 + time.Second))
	s.StopAnswer(lrrp.ResultInvalidCommand, (t0 + 2*time.Second))
	wantState(t, s, (t0 + 2*time.Second), lrrp.SubscriptionStopFailed)
	if s.Result != lrrp.ResultInvalidCommand || !s.HasResult {
		t.Errorf("result %+v", s)
	}
	if !s.StopAnswer(lrrp.ResultSuccess, t0) || s.State != lrrp.SubscriptionStopped {
		t.Error("a repeated stop answer")
	}
}

func TestSubscriptionParams(t *testing.T) {
	t.Parallel()

	s := started(t)
	s.Answer(lrrp.ResultSuccess, t0)
	far := (t0 + 24*time.Hour)
	if got := s.Status(far, lrrp.SubscriptionParams{}); got != lrrp.SubscriptionAccepted {
		t.Errorf("stale off: %s", got)
	}
	if got := s.Status((t0 + 5*time.Minute), lrrp.SubscriptionParams{StaleIntervals: 5}); got != lrrp.SubscriptionStale {
		t.Errorf("5 intervals: %s", got)
	}
	if got := s.Status((t0 + 4*time.Minute), lrrp.SubscriptionParams{StaleIntervals: 5}); got != lrrp.SubscriptionAccepted {
		t.Errorf("4 minutes of 5 intervals: %s", got)
	}
	short := new(lrrp.Subscription)
	if err := short.Start([]byte{1}, 0, t0); err != nil {
		t.Fatal(err)
	}
	short.Answer(lrrp.ResultSuccess, t0)
	if got := short.Status((t0 + 3*time.Second), params); got != lrrp.SubscriptionStale {
		t.Errorf("an interval of 0 counts as one second: %s", got)
	}
}

func TestSubscriptionNoRequest(t *testing.T) {
	t.Parallel()

	var s lrrp.Subscription
	if s.Matches([]byte{0}) || s.Resend(t0) || s.Answer(lrrp.ResultSuccess, t0) || s.Report(t0) || s.StopSent(t0) || s.StopAnswer(lrrp.ResultSuccess, t0) || s.Settle(t0, params) {
		t.Error("an empty subscription changed")
	}
	if len(s.RequestID()) != 0 {
		t.Error("ID")
	}
	for _, id := range [][]byte{nil, make([]byte, lrrp.MaxRequestIDLength+1)} {
		if err := s.Start(id, time.Second, t0); !errors.Is(err, lrrp.ErrRequestID) || s.State != 0 {
			t.Errorf("Start(%d octets): %v, %+v", len(id), err, s)
		}
	}
}

func TestSubscriptionStartForgets(t *testing.T) {
	t.Parallel()

	s := started(t)
	s.Answer(lrrp.ResultSuccess, t0)
	s.Report(t0)
	s.StopSent(t0)
	if err := s.Start([]byte{9}, time.Hour, (t0 + time.Minute)); err != nil {
		t.Fatal(err)
	}
	if s.State != lrrp.SubscriptionPending || s.AnsweredAt != 0 || s.ReportedAt != 0 || s.Interval != time.Hour || !s.Matches([]byte{9}) || s.Matches([]byte{7}) {
		t.Errorf("%+v", s)
	}
}

func TestSubscriptionStateNames(t *testing.T) {
	t.Parallel()

	for s := lrrp.SubscriptionConfigured; s <= lrrp.SubscriptionFailed; s++ {
		back, ok := lrrp.ParseSubscriptionState(s.String())
		if !ok || back != s {
			t.Errorf("%d: %q parses to %d %v", s, s.String(), back, ok)
		}
	}
	if lrrp.SubscriptionState(0).String() != "SubscriptionState(0)" || lrrp.SubscriptionState(99).String() != "SubscriptionState(99)" {
		t.Error("unnamed values")
	}
	if _, ok := lrrp.ParseSubscriptionState("off"); ok {
		t.Error("parsed off")
	}
	for s, want := range map[lrrp.SubscriptionState]bool{
		lrrp.SubscriptionConfigured: false, lrrp.SubscriptionPending: true, lrrp.SubscriptionReporting: true, lrrp.SubscriptionStale: true,
		lrrp.SubscriptionStopping: true, lrrp.SubscriptionStopped: false, lrrp.SubscriptionStopFailed: true, lrrp.SubscriptionFailed: true, 0: false,
	} {
		if s.Open() != want {
			t.Errorf("%s Open %v", s, s.Open())
		}
	}
}

func TestSubscriptionNilReceiver(t *testing.T) {
	t.Parallel()

	var s *lrrp.Subscription
	if err := s.Start([]byte{1}, time.Second, t0); !errors.Is(err, dmrgo.ErrNilReceiver) {
		t.Errorf("Start: %v", err)
	}
	if s.Matches([]byte{1}) || s.Resend(t0) || s.Answer(lrrp.ResultSuccess, t0) || s.Report(t0) || s.StopSent(t0) || s.StopAnswer(lrrp.ResultSuccess, t0) || s.Settle(t0, params) {
		t.Error("a nil subscription changed")
	}
	if len(s.RequestID()) != 0 || s.Status(t0, params) != 0 {
		t.Error("a nil subscription has a state")
	}
}
