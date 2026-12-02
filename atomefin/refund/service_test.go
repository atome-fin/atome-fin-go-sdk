package refund_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/atome-fin/atome-fin-go-sdk/atomefin"
	"github.com/atome-fin/atome-fin-go-sdk/atomefin/payment"
	"github.com/atome-fin/atome-fin-go-sdk/atomefin/refund"
	"github.com/atome-fin/atome-fin-go-sdk/atomefin/transport"
)

// ---------- Test scaffolding (mirrors payment/service_test.go) ----------

func mustClient(t testing.TB, srv *httptest.Server, extra ...atomefin.Option) *atomefin.Client {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(priv),
	})
	opts := []atomefin.Option{
		atomefin.WithPrivateKeyPEM(pemBytes),
		atomefin.WithBaseURL(srv.URL),
		atomefin.WithPartnerID("partner-test"),
		atomefin.WithRetry(transport.RetryPolicy{
			MaxAttempts:           3,
			Base:                  1 * time.Millisecond,
			Cap:                   5 * time.Millisecond,
			Jitter:                0,
			RetryOnStatus:         transport.DefaultRetryOnStatus,
			RetryOnTransportError: transport.DefaultRetryOnTransportError,
		}),
	}
	opts = append(opts, extra...)
	c, err := atomefin.New(opts...)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func mustValidationError(t *testing.T, err error, wantField string) {
	t.Helper()
	var ve *atomefin.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("err = %v; want *ValidationError", err)
	}
	if !strings.Contains(ve.Error(), wantField) {
		t.Errorf("err = %v; want mention of %q", ve, wantField)
	}
}

// ---------- Refund POST happy path ----------

func TestService_Refund_Success(t *testing.T) {
	var gotPath string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"refunded","data":{"requestId":"r-1","captureRequestId":"CAP-1","refundId":"RFD-1","currency":"IDR","refundAmount":1000,"status":"SUCCESS"}}`))
	}))
	defer srv.Close()

	c := mustClient(t, srv)
	resp, err := refund.New(c).Refund(context.Background(), &refund.RefundParam{
		RequestID:            "r-1",
		ExternalReferenceUID: "u-1",
		OrderID:              "CAP-1",
		RefundAmount:         1000,
		SubOrders: []refund.SubOrderRefundRequest{
			{SubOrderID: "so-1", Amount: 1000},
		},
		ExtendInfo: &refund.RefundExtendInfo{OrderType: "GRAB_FOOD"},
	})
	if err != nil {
		t.Fatalf("Refund: %v", err)
	}
	if !resp.IsTerminal() {
		t.Error("expected terminal")
	}
	if resp.Data.RefundID != "RFD-1" {
		t.Errorf("RefundID = %q", resp.Data.RefundID)
	}
	if gotPath != "/refund" {
		t.Errorf("path = %q, want /refund", gotPath)
	}
	if !strings.Contains(string(gotBody), `"requestId":"r-1"`) {
		t.Errorf("body missing requestId: %s", gotBody)
	}
}

func TestService_Refund_AutoMintsRequestID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok"}`))
	}))
	defer srv.Close()

	c := mustClient(t, srv)
	req := &refund.RefundParam{
		ExternalReferenceUID: "u-1",
		OrderID:              "CAP-1",
		RefundAmount:         1,
		SubOrders: []refund.SubOrderRefundRequest{
			{SubOrderID: "so-1", Amount: 1},
		},
		ExtendInfo: &refund.RefundExtendInfo{OrderType: "GRAB_FOOD"},
	}
	if _, err := refund.New(c).Refund(context.Background(), req); err != nil {
		t.Fatalf("Refund: %v", err)
	}
	if req.RequestID == "" {
		t.Error("RequestID was not auto-minted")
	}
	if len(req.RequestID) > 64 {
		t.Errorf("auto-minted requestId exceeds spec maxlength 64: %d", len(req.RequestID))
	}
}

func TestService_Refund_4xxBecomesAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		_, _ = w.Write([]byte(`{"code":"PARAMS_MISSING","message":"x"}`))
	}))
	defer srv.Close()

	c := mustClient(t, srv)
	_, err := refund.New(c).Refund(context.Background(), &refund.RefundParam{
		RequestID:            "r-1",
		ExternalReferenceUID: "u-1",
		OrderID:              "CAP-1",
		RefundAmount:         1,
		SubOrders: []refund.SubOrderRefundRequest{
			{SubOrderID: "so-1", Amount: 1},
		},
		ExtendInfo: &refund.RefundExtendInfo{OrderType: "GRAB_FOOD"},
	})
	var ae *atomefin.APIError
	if !errors.As(err, &ae) {
		t.Fatalf("err = %v; want *APIError", err)
	}
	if ae.Code != atomefin.CodeParamsMissing {
		t.Errorf("Code = %q", ae.Code)
	}
}

// ---------- QueryRefund GET happy path ----------

func TestService_QueryRefund_Success(t *testing.T) {
	var gotPath, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok","data":{"requestId":"r-1","captureRequestId":"CAP-1","refundId":"RFD-1","currency":"IDR","refundAmount":1000,"status":"SUCCESS"}}`))
	}))
	defer srv.Close()

	c := mustClient(t, srv)
	resp, err := refund.New(c).QueryRefund(context.Background(), "r-1", "u-1")
	if err != nil {
		t.Fatalf("QueryRefund: %v", err)
	}
	if !resp.IsTerminal() {
		t.Error("expected terminal")
	}
	if gotPath != "/query-refund" {
		t.Errorf("path = %q, want /query-refund", gotPath)
	}
	// Alphabetical canonical → externalReferenceUid before requestId.
	if gotQuery != "externalReferenceUid=u-1&requestId=r-1" {
		t.Errorf("RawQuery = %q, want externalReferenceUid=u-1&requestId=r-1", gotQuery)
	}
}

func TestService_QueryRefund_4xxBecomesAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		_, _ = w.Write([]byte(`{"code":"NOT_FOUND","message":"unknown requestId"}`))
	}))
	defer srv.Close()

	c := mustClient(t, srv)
	_, err := refund.New(c).QueryRefund(context.Background(), "r-missing", "u-1")
	var ae *atomefin.APIError
	if !errors.As(err, &ae) {
		t.Fatalf("err = %v; want *APIError", err)
	}
	if ae.Code != atomefin.CodeNotFound {
		t.Errorf("Code = %q", ae.Code)
	}
}

// ---------- Polling helper ----------

func TestService_RefundPollUntilTerminal_PollsUntilSuccess(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&hits, 1)
		if n < 2 {
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok","data":{"requestId":"r-1","captureRequestId":"CAP-1","refundId":"RFD-1","currency":"IDR","refundAmount":1,"status":"PROCESSING"}}`))
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok","data":{"requestId":"r-1","captureRequestId":"CAP-1","refundId":"RFD-1","currency":"IDR","refundAmount":1,"status":"SUCCESS"}}`))
	}))
	defer srv.Close()

	c := mustClient(t, srv)
	resp, err := refund.New(c).RefundPollUntilTerminal(context.Background(), &refund.RefundParam{
		RequestID:            "r-1",
		ExternalReferenceUID: "u-1",
		OrderID:              "CAP-1",
		RefundAmount:         1,
		SubOrders: []refund.SubOrderRefundRequest{
			{SubOrderID: "so-1", Amount: 1},
		},
		ExtendInfo: &refund.RefundExtendInfo{OrderType: "GRAB_FOOD"},
	}, payment.PollOptions{
		MaxWait:      2 * time.Second,
		InitialDelay: 1 * time.Millisecond,
		MaxDelay:     5 * time.Millisecond,
		Multiplier:   1.5,
	})
	if err != nil {
		t.Fatalf("RefundPollUntilTerminal: %v", err)
	}
	if !resp.IsTerminal() {
		t.Error("expected terminal")
	}
	if got := atomic.LoadInt32(&hits); got < 2 {
		t.Errorf("hits = %d, want >= 2", got)
	}
}

func TestService_RefundPollUntilTerminal_StopsOnSynchronousRejection(t *testing.T) {
	for name, body := range map[string]string{
		"data null":   `{"code":"REFUNDABLE_AMOUNT_INSUFFICIENT","message":"insufficient","data":null}`,
		"data absent": `{"code":"REFUNDABLE_AMOUNT_INSUFFICIENT","message":"insufficient"}`,
		"data empty":  `{"code":"REFUNDABLE_AMOUNT_INSUFFICIENT","message":"insufficient","data":{}}`,
	} {
		t.Run(name, func(t *testing.T) {
			var hits int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&hits, 1)
				_, _ = w.Write([]byte(body))
			}))
			defer srv.Close()

			resp, err := refund.New(mustClient(t, srv)).RefundPollUntilTerminal(context.Background(), &refund.RefundParam{
				RequestID:            "r-1",
				ExternalReferenceUID: "u-1",
				OrderID:              "CAP-1",
				RefundAmount:         1,
				SubOrders:            []refund.SubOrderRefundRequest{{SubOrderID: "so-1", Amount: 1}},
				ExtendInfo:           &refund.RefundExtendInfo{OrderType: "GRAB_FOOD"},
			}, payment.PollOptions{MaxWait: 2 * time.Second, InitialDelay: time.Millisecond})

			var rejection *atomefin.BusinessRejectionError
			if resp != nil || !errors.As(err, &rejection) {
				t.Fatalf("resp=%+v err=%v; want nil resp and *BusinessRejectionError", resp, err)
			}
			if rejection.Code != "REFUNDABLE_AMOUNT_INSUFFICIENT" || rejection.Message != "insufficient" {
				t.Errorf("rejection = %+v", rejection)
			}
			if got := atomic.LoadInt32(&hits); got != 1 {
				t.Errorf("hits = %d; want 1", got)
			}
		})
	}
}

// ---------- Constructor ----------

func TestNew_NilClient_ReturnsNil(t *testing.T) {
	if refund.New(nil) != nil {
		t.Error("refund.New(nil) must return nil")
	}
}

// ---------- Nil-receiver safety ----------

func TestNilService_AllMethodsReturnError(t *testing.T) {
	var svc *refund.Service

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("nil receiver panicked: %v", r)
		}
	}()

	if _, err := svc.Refund(context.Background(), &refund.RefundParam{}); err == nil {
		t.Error("Refund on nil receiver: want error, got nil")
	}
	if _, err := svc.QueryRefund(context.Background(), "r", "u"); err == nil {
		t.Error("QueryRefund on nil receiver: want error, got nil")
	}
	if _, err := svc.RefundPollUntilTerminal(context.Background(), &refund.RefundParam{}, payment.PollOptions{MaxWait: time.Second}); err == nil {
		t.Error("RefundPollUntilTerminal on nil receiver: want error, got nil")
	}
	if got := svc.Client(); got != nil {
		t.Error("Client() on nil receiver must return nil")
	}
}

// ---------- Pass-through ----------

// Request fields are not validated client-side; malformed payloads
// reach the gateway, which owns required/length/enum/sum rules.

func TestRefund_PassesMalformedFieldsThrough(t *testing.T) {
	var gotBody string
	c := mustClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok"}`))
	})))
	svc := refund.New(c)

	req := &refund.RefundParam{
		RequestID:            strings.Repeat("a", 65),
		ExternalReferenceUID: "",
		OrderID:              "",
		RefundAmount:         1000,
		SubOrders:            []refund.SubOrderRefundRequest{{SubOrderID: "s", Amount: 999}},
	}
	if _, err := svc.Refund(context.Background(), req); err != nil {
		t.Fatalf("Refund: %v; want pass-through", err)
	}
	if !strings.Contains(gotBody, `"refundAmount":1000`) || !strings.Contains(gotBody, `"amount":999`) {
		t.Errorf("body did not preserve mismatched amounts: %s", gotBody)
	}
}

func TestRefund_NilRequest(t *testing.T) {
	c := mustClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))
	if _, err := refund.New(c).Refund(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil request")
	}
}

func TestQueryRefund_PassesEmptyAndLongParamsThrough(t *testing.T) {
	var gotQuery string
	c := mustClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok"}`))
	})))
	long := strings.Repeat("a", 65)
	if _, err := refund.New(c).QueryRefund(context.Background(), long, ""); err != nil {
		t.Fatalf("QueryRefund: %v; want pass-through", err)
	}
	if !strings.Contains(gotQuery, "requestId="+long) || !strings.Contains(gotQuery, "externalReferenceUid=") {
		t.Errorf("RawQuery = %q; want unvalidated params", gotQuery)
	}
}

// ---------- New order types ----------

func TestRefund_NewOrderTypes(t *testing.T) {
	for _, tc := range []struct {
		typ  refund.OrderType
		want string
	}{
		{refund.OrderTypeDigitalGoods, "DIGITAL_GOODS"},
		{refund.OrderTypeDineOut, "DINE_OUT"},
		{refund.OrderTypeExpress, "EXPRESS"},
	} {
		if !tc.typ.IsValid() {
			t.Errorf("%q.IsValid() = false; want true", tc.typ)
		}
		if string(tc.typ) != tc.want {
			t.Errorf("order type = %q; want %q", tc.typ, tc.want)
		}
	}
}
