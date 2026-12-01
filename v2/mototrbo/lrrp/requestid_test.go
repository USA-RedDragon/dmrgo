package lrrp_test

import (
	"testing"

	"github.com/USA-RedDragon/dmrgo/v2/mototrbo/lrrp"
)

func TestSameRequestID(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		a, b []byte
		want bool
	}{
		{[]byte{0x24, 0x68, 0xac, 0xe0}, []byte{0x24, 0x68, 0xac, 0xe0}, true},
		{[]byte{0x24, 0x68, 0xac, 0xe0}, []byte{0x24, 0x68, 0xac, 0xe1}, false},
		{[]byte{5}, []byte{0, 0, 0, 5}, true},
		{[]byte{0, 5}, []byte{5}, true},
		{[]byte{5}, []byte{5, 0}, false},
		{[]byte{0}, []byte{0, 0}, true},
		{nil, nil, false},
		{[]byte{1}, nil, false},
		{nil, []byte{1}, false},
	} {
		if got := lrrp.SameRequestID(tt.a, tt.b); got != tt.want {
			t.Errorf("%x vs %x: %v, want %v", tt.a, tt.b, got, tt.want)
		}
		if got := lrrp.SameRequestID(tt.b, tt.a); got != tt.want {
			t.Errorf("%x vs %x: %v, want %v", tt.b, tt.a, got, tt.want)
		}
	}
}

func TestMatchesRequestID(t *testing.T) {
	t.Parallel()

	long := decode(t, specReport)
	if !long.Report.MatchesRequestID(unhex(t, "2468ace0")) || long.Report.MatchesRequestID(unhex(t, "2468ace1")) {
		t.Errorf("long ID of the spec report: %s", long.String())
	}
	short := &lrrp.Message{Document: lrrp.DocumentTriggeredAnswer}
	short.Report.ShortRequestID, short.Report.HasShortRequestID = 7, true
	if !short.Report.MatchesRequestID([]byte{7}) || !short.Report.MatchesRequestID([]byte{0, 0, 0, 7}) || short.Report.MatchesRequestID([]byte{8}) {
		t.Error("short ID report")
	}
	req := decode(t, "0f0622042468ace0")
	if !req.Request.MatchesRequestID(unhex(t, "2468ace0")) || req.Request.MatchesRequestID([]byte{7}) {
		t.Errorf("stop request %s", req.String())
	}
	req.Request.ShortRequestID, req.Request.HasShortRequestID = 7, true
	if !req.Request.MatchesRequestID([]byte{7}) {
		t.Error("short ID request")
	}
	var none *lrrp.Report
	if none.MatchesRequestID([]byte{1}) || (*lrrp.Request)(nil).MatchesRequestID([]byte{1}) {
		t.Error("nil matches")
	}
}
