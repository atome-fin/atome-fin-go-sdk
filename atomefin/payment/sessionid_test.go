package payment_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/atome-fin/atome-fin-go-sdk/atomefin/payment"
)

// The `sessionid` header is transport metadata, not a JSON field: the
// SDK always forwards a non-empty value verbatim, including values
// beyond the spec's maxLength. Required/format rules stay with the
// gateway.

func TestAuth_EmptySessionidStillSent(t *testing.T) {
	var gotHeader string
	c := mustClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("sessionid")
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok","data":{"status":"SUCCESS"}}`))
	})))
	req := &payment.AuthRequest{
		ExternalReferenceUID: "u-1",
		TotalAmount:          1,
		PeriodType:           1,
		SubOrders:            []payment.SubOrder{specSampleSubOrder(1)},
		ExtendInfo:           specSampleRequestExtendInfo(),
	}
	if _, err := payment.New(c).Auth(context.Background(), req); err != nil {
		t.Fatalf("Auth: %v; want pass-through", err)
	}
	if gotHeader != "" {
		t.Errorf("sessionid header = %q; want empty", gotHeader)
	}
}

func TestAuth_PassesLongSessionidThrough(t *testing.T) {
	long := strings.Repeat("a", 65)
	var gotHeader, gotBody string
	c := mustClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("sessionid")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok","data":{"status":"SUCCESS"}}`))
	})))
	req := &payment.AuthRequest{
		ExternalReferenceUID: "u-1",
		TotalAmount:          1,
		PeriodType:           1,
		SubOrders:            []payment.SubOrder{specSampleSubOrder(1)},
		ExtendInfo:           specSampleRequestExtendInfo(),
		Sessionid:            long,
	}
	if _, err := payment.New(c).Auth(context.Background(), req); err != nil {
		t.Fatalf("Auth: %v; want pass-through", err)
	}
	if gotHeader != long {
		t.Errorf("sessionid header = %q; want %q", gotHeader, long)
	}
	if strings.Contains(gotBody, "sessionid") {
		t.Errorf("sessionid must not appear in the signed JSON body: %s", gotBody)
	}
}
