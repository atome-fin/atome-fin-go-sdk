package repayment_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/atome-fin/atome-fin-go-sdk/atomefin/repayment"
)

// ---------- Pass-through ----------

func TestRepayment_PassesMalformedFieldsThrough(t *testing.T) {
	var gotBody string
	c := mustClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok"}`))
	})))
	req := &repayment.RepaymentParam{
		RequestID:            strings.Repeat("a", 65),
		ExternalReferenceUID: "",
		RepaymentAmount:      0,
		RepaymentApplyTime:   0,
	}
	if _, err := repayment.New(c).Repayment(context.Background(), req); err != nil {
		t.Fatalf("Repayment: %v; want pass-through", err)
	}
	if !strings.Contains(gotBody, `"repaymentAmount":0`) {
		t.Errorf("body missing zero repaymentAmount: %s", gotBody)
	}
}

func TestRepayment_NilRequest(t *testing.T) {
	c := mustClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))
	if _, err := repayment.New(c).Repayment(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil request")
	}
}

func TestQueryRepayment_PassesEmptyAndLongParamsThrough(t *testing.T) {
	var gotQuery string
	c := mustClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok"}`))
	})))
	long := strings.Repeat("a", 65)
	if _, err := repayment.New(c).QueryRepayment(context.Background(), long, ""); err != nil {
		t.Fatalf("QueryRepayment: %v; want pass-through", err)
	}
	if !strings.Contains(gotQuery, "requestId="+long) || !strings.Contains(gotQuery, "externalReferenceUid=") {
		t.Errorf("RawQuery = %q; want unvalidated params", gotQuery)
	}
}

// ---------- RepaymentEvent / RepaymentStatus enums ----------

func TestRepaymentEvent_IsValid(t *testing.T) {
	if !repayment.RepaymentEventNormal.IsValid() {
		t.Errorf("%q.IsValid() = false; want true", repayment.RepaymentEventNormal)
	}
	for _, e := range []repayment.RepaymentEvent{
		repayment.RepaymentEvent("UNKNOWN"),
		repayment.RepaymentEvent(""),
	} {
		if e.IsValid() {
			t.Errorf("%q.IsValid() = true; want false", e)
		}
	}
	// String() returns wire literal verbatim.
	if got := repayment.RepaymentEventNormal.String(); got != "NORMAL" {
		t.Errorf("Normal.String() = %q, want %q", got, "NORMAL")
	}
}

func TestRepaymentStatus_IsValid(t *testing.T) {
	for _, s := range []repayment.RepaymentStatus{
		repayment.StatusRepaid,
		repayment.StatusUnpaid,
		repayment.StatusPartialRepaid,
	} {
		if !s.IsValid() {
			t.Errorf("%q.IsValid() = false; want true", s)
		}
	}
	if repayment.RepaymentStatus("UNKNOWN").IsValid() {
		t.Error("UNKNOWN.IsValid() must be false")
	}
	if got := repayment.StatusPartialRepaid.String(); got != "PARTIAL_REPAID" {
		t.Errorf("PartialRepaid.String() = %q, want %q", got, "PARTIAL_REPAID")
	}
}
