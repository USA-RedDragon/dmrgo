package lrrp_test

import (
	"testing"

	"github.com/USA-RedDragon/dmrgo/v2/mototrbo/lrrp"
)

func TestResultClass(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		code lrrp.ResultCode
		want lrrp.ResultClass
	}{
		{lrrp.ResultSuccess, lrrp.ResultAccepted},
		{lrrp.ResultDuplicateRequest, lrrp.ResultAccepted},
		{lrrp.ResultNoGPS, lrrp.ResultTemporary},
		{lrrp.ResultGPSInitializing, lrrp.ResultTemporary},
		{lrrp.ResultInvalidCommand, lrrp.ResultFatal},
		{5, lrrp.ResultFatal},
		{0x1FF, lrrp.ResultFatal},
	} {
		if got := tt.code.Class(); got != tt.want {
			t.Errorf("%s: %s, want %s", tt.code, got, tt.want)
		}
		if tt.code.Accepted() != (tt.want == lrrp.ResultAccepted) || tt.code.Temporary() != (tt.want == lrrp.ResultTemporary) {
			t.Errorf("%s: Accepted %v Temporary %v", tt.code, tt.code.Accepted(), tt.code.Temporary())
		}
	}
	if lrrp.ResultAccepted.String() != "Accepted" || lrrp.ResultTemporary.String() != "Temporary" || lrrp.ResultFatal.String() != "Fatal" || lrrp.ResultClass(9).String() != "ResultClass(9)" {
		t.Error("class names")
	}
}

func TestOutcomeOfSpecDocuments(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name  string
		hex   string
		code  lrrp.ResultCode
		found bool
		class lrrp.ResultClass
	}{
		{"spec report without a result", specReport, 0, false, lrrp.ResultFatal},
		{"error report", "070c22042468ace0390503515355", 5, true, lrrp.ResultFatal},
		{"stop answer with the success token", "110722042468ace038", lrrp.ResultSuccess, true, lrrp.ResultAccepted},
		{"triggered report", "0d0f22042468ace066118ecd8d118ad47b", 0, false, lrrp.ResultFatal},
	} {
		m := decode(t, tt.hex)
		code, ok := m.Report.Outcome()
		if code != tt.code || ok != tt.found || (ok && code.Class() != tt.class) {
			t.Errorf("%s: %s %v, want %s %v", tt.name, code, ok, tt.code, tt.found)
		}
	}
}

func TestOutcomePrecedence(t *testing.T) {
	t.Parallel()

	var r lrrp.Report
	if _, ok := r.Outcome(); ok {
		t.Error("empty report has an outcome")
	}
	r.Success = true
	if c, ok := r.Outcome(); !ok || c != lrrp.ResultSuccess {
		t.Errorf("success token: %s %v", c, ok)
	}
	r.Error, r.HasError = lrrp.OperationError{Code: lrrp.ResultNoGPS}, true
	if c, _ := r.Outcome(); c != lrrp.ResultNoGPS {
		t.Errorf("error over success: %s", c)
	}
	r.Result, r.HasResult = lrrp.ResultDuplicateRequest, true
	if c, _ := r.Outcome(); c != lrrp.ResultDuplicateRequest {
		t.Errorf("result over error: %s", c)
	}
	if _, ok := (*lrrp.Report)(nil).Outcome(); ok {
		t.Error("nil report has an outcome")
	}
}
