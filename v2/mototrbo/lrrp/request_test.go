package lrrp_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/USA-RedDragon/dmrgo/v2"
	"github.com/USA-RedDragon/dmrgo/v2/mototrbo/lrrp"
)

func TestBuildRequests(t *testing.T) {
	t.Parallel()

	id := unhex(t, "2468ace0")
	m := new(lrrp.Message)
	for _, tt := range []struct {
		name  string
		build func() error
	}{
		{"triggered", func() error { return m.SetTriggeredRequest(id, 60) }},
		{"immediate", func() error { return m.SetImmediateRequest(id) }},
		{"stop", func() error { return m.SetStopRequest(id) }},
	} {
		if err := tt.build(); err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		out, err := m.AppendBinary(nil)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		back := new(lrrp.Message)
		if err := lrrp.DecodeMessageInto(back, out); err != nil {
			t.Fatalf("%s: %x: %v", tt.name, out, err)
		}
		if !back.Request.HasRequestID || !bytes.Equal(back.Request.RequestID, id) {
			t.Errorf("%s: request ID %x", tt.name, back.Request.RequestID)
		}
		if tt.name == "stop" && !bytes.Equal(out, unhex(t, "0f0622042468ace0")) {
			t.Errorf("stop request %x, want the spec document 0f0622042468ace0", out)
		}
	}
}

func TestBuildTriggeredRequestFields(t *testing.T) {
	t.Parallel()

	m := new(lrrp.Message)
	if err := m.SetTriggeredRequest([]byte{1, 2, 3, 4}, 90); err != nil {
		t.Fatal(err)
	}
	out, err := m.AppendBinary(nil)
	if err != nil {
		t.Fatal(err)
	}
	back := new(lrrp.Message)
	if err := lrrp.DecodeMessageInto(back, out); err != nil {
		t.Fatal(err)
	}
	q := &back.Request
	if back.Document != lrrp.DocumentTriggeredRequest || !q.Periodic || !q.HasInterval || q.Interval != 90 ||
		!q.AccuracyAndTime || !q.Speed || !q.Direction || q.OneShot || q.Altitude {
		t.Errorf("triggered request %s", back.String())
	}
	if err := m.SetImmediateRequest([]byte{9}); err != nil {
		t.Fatal(err)
	}
	if out, err = m.AppendBinary(nil); err != nil {
		t.Fatal(err)
	}
	if err := lrrp.DecodeMessageInto(back, out); err != nil {
		t.Fatal(err)
	}
	if back.Document != lrrp.DocumentImmediateRequest || back.Request.Periodic || back.Request.HasInterval || !back.Request.AccuracyAndTime {
		t.Errorf("immediate request %s", back.String())
	}
}

func TestBuildReusesTheMessage(t *testing.T) {
	t.Parallel()

	m := new(lrrp.Message)
	if err := m.SetTriggeredRequest([]byte{1}, 60); err != nil {
		t.Fatal(err)
	}
	if err := m.SetStopRequest([]byte{2}); err != nil {
		t.Fatal(err)
	}
	if q := &m.Request; q.Periodic || q.HasInterval || q.AccuracyAndTime || m.Document != lrrp.DocumentStopRequest {
		t.Errorf("stale fields %s", m.String())
	}
}

func TestBuildErrors(t *testing.T) {
	t.Parallel()

	m := new(lrrp.Message)
	long := make([]byte, lrrp.MaxRequestIDLength+1)
	for name, tt := range map[string]struct {
		err  error
		want error
	}{
		"empty triggered":   {m.SetTriggeredRequest(nil, 60), lrrp.ErrRequestID},
		"long triggered":    {m.SetTriggeredRequest(long, 60), lrrp.ErrRequestID},
		"zero interval":     {m.SetTriggeredRequest([]byte{1}, 0), lrrp.ErrInterval},
		"empty immediate":   {m.SetImmediateRequest(nil), lrrp.ErrRequestID},
		"long stop":         {m.SetStopRequest(long), lrrp.ErrRequestID},
		"nil triggered":     {(*lrrp.Message)(nil).SetTriggeredRequest([]byte{1}, 60), dmrgo.ErrNilReceiver},
		"nil zero interval": {(*lrrp.Message)(nil).SetTriggeredRequest([]byte{1}, 0), dmrgo.ErrNilReceiver},
		"nil immediate":     {(*lrrp.Message)(nil).SetImmediateRequest([]byte{1}), dmrgo.ErrNilReceiver},
		"nil stop":          {(*lrrp.Message)(nil).SetStopRequest([]byte{1}), dmrgo.ErrNilReceiver},
	} {
		if !errors.Is(tt.err, tt.want) {
			t.Errorf("%s: %v, want %v", name, tt.err, tt.want)
		}
	}
	if m.Document != 0 {
		t.Errorf("a failed build changed the message: %s", m.String())
	}
	if err := m.SetTriggeredRequest(make([]byte, lrrp.MaxRequestIDLength), 1); err != nil {
		t.Errorf("longest ID: %v", err)
	}
}
