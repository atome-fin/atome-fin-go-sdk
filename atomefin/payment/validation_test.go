package payment_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/atome-fin/atome-fin-go-sdk/atomefin"
	"github.com/atome-fin/atome-fin-go-sdk/atomefin/payment"
)

// The SDK defines the payment wire types but deliberately leaves every
// field-level rule to the gateway: required fields, maxLength bounds,
// enum membership, sub-order counts, amount minimums, and cross-field
// sums are all transmitted as-is. These tests pin that pass-through
// contract and the remaining nil-request guard.

// captureServer records the last request and answers SUCCESS so the
// caller can assert the request actually reached the network.
func captureServer(t *testing.T, path string) (*httptest.Server, *string) {
	t.Helper()
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			t.Errorf("path = %q; want %q", r.URL.Path, path)
		}
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok","data":{"status":"SUCCESS"}}`))
	}))
	t.Cleanup(srv.Close)
	return srv, &body
}

func TestAuth_Validate_NilRequest(t *testing.T) {
	c := mustClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))
	_, err := payment.New(c).Auth(context.Background(), nil)
	if err == nil || !strings.Contains(err.Error(), "nil") {
		t.Errorf("err = %v; want nil-request validation", err)
	}
}

func TestAuth_PassesMalformedFieldsThrough(t *testing.T) {
	srv, body := captureServer(t, "/auth")
	c := mustClient(t, srv)

	req := &payment.AuthRequest{
		RequestID:            strings.Repeat("a", 65),
		ExternalReferenceUID: "",
		TotalAmount:          0,
		PeriodType:           3,
		SubOrders:            []payment.SubOrder{{SubOrderID: "", Amount: 0}},
		ExtendInfo: &payment.RequestExtendInfo{
			OrderType: payment.PaymentOrderType("NOT_A_SPEC_VALUE"),
		},
		Sessionid: strings.Repeat("s", 65),
	}
	if _, err := payment.New(c).Auth(context.Background(), req); err != nil {
		t.Fatalf("Auth: %v; want pass-through", err)
	}
	for _, want := range []string{strings.Repeat("a", 65), `"orderType":"NOT_A_SPEC_VALUE"`} {
		if !strings.Contains(*body, want) {
			t.Errorf("request body missing %q: %s", want, *body)
		}
	}
}

func TestCapture_Validate_NilRequest(t *testing.T) {
	c := mustClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))
	_, err := payment.New(c).Capture(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCapture_PassesMalformedFieldsThrough(t *testing.T) {
	srv, body := captureServer(t, "/capture")
	c := mustClient(t, srv)

	req := &payment.CaptureRequest{
		RequestID:            strings.Repeat("c", 65),
		ExternalReferenceUID: "",
		AuthOrderID:          "",
		TotalAmount:          1000,
		PeriodType:           3,
		SubOrders:            []payment.SubOrder{specSampleSubOrder(2)},
		ExtendInfo:           specSampleRequestExtendInfo(),
	}
	if _, err := payment.New(c).Capture(context.Background(), req); err != nil {
		t.Fatalf("Capture: %v; want pass-through", err)
	}
	if !strings.Contains(*body, `"totalAmount":1000`) || !strings.Contains(*body, `"amount":2`) {
		t.Errorf("request body did not preserve mismatched amounts: %s", *body)
	}
}

func TestReAuth_PassesMalformedFieldsThrough(t *testing.T) {
	srv, body := captureServer(t, "/reAuth")
	c := mustClient(t, srv)

	req := &payment.ReAuthRequest{
		RequestID:            "r-1",
		ExternalReferenceUID: "",
		AuthOrderID:          "",
		TotalAmount:          2,
		PeriodType:           3,
		SubOrders:            []payment.SubOrder{specSampleSubOrder(2)},
		ExtendInfo:           specSampleRequestExtendInfo(),
	}
	if _, err := payment.New(c).ReAuth(context.Background(), req); err != nil {
		t.Fatalf("ReAuth: %v; want pass-through", err)
	}
	if *body == "" {
		t.Error("request body empty; ReAuth must reach the server")
	}
}

func TestVoidAuth_Validate_NilRequest(t *testing.T) {
	c := mustClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))
	_, err := payment.New(c).VoidAuth(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestVoidAuth_PassesMissingFieldsThrough(t *testing.T) {
	srv, body := captureServer(t, "/voidAuth")
	c := mustClient(t, srv)

	req := &payment.VoidAuthRequest{RequestID: strings.Repeat("a", 65)}
	if _, err := payment.New(c).VoidAuth(context.Background(), req); err != nil {
		t.Fatalf("VoidAuth: %v; want pass-through", err)
	}
	if !strings.Contains(*body, strings.Repeat("a", 65)) {
		t.Errorf("request body missing over-long requestId: %s", *body)
	}
}

// ---------- Service.Client + nil-receiver ----------

func TestService_ClientAccessor(t *testing.T) {
	cl := mustClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))
	svc := payment.New(cl)
	if svc.Client() != cl {
		t.Error("Service.Client() did not return the wrapped *atomefin.Client")
	}
}

// ---------- New order types ----------

func TestPaymentOrderType_NewConsumptionTypes(t *testing.T) {
	for _, want := range []payment.PaymentOrderType{
		payment.OrderTypeDigitalGoods,
		payment.OrderTypeDineOut,
		payment.OrderTypeExpress,
	} {
		if !want.IsValid() {
			t.Errorf("%q.IsValid() = false; want true", want)
		}
	}
	if got := string(payment.OrderTypeDigitalGoods); got != "DIGITAL_GOODS" {
		t.Errorf("OrderTypeDigitalGoods = %q", got)
	}
	if got := string(payment.OrderTypeDineOut); got != "DINE_OUT" {
		t.Errorf("OrderTypeDineOut = %q", got)
	}
	if got := string(payment.OrderTypeExpress); got != "EXPRESS" {
		t.Errorf("OrderTypeExpress = %q", got)
	}
}

// TestSkuInfo_QuantityAndSubOrderPeriodTypePassThrough pins the
// 2026-11-18 / 2026-11-19 wire contracts: quantity is serialized for
// DIGITAL_GOODS and DINE_OUT SKUs, and a sub-order periodType is sent
// verbatim even when it differs from the order-level tenor.
func TestSkuInfo_QuantityAndSubOrderPeriodTypePassThrough(t *testing.T) {
	subPeriod := 1
	req := &payment.AuthRequest{
		RequestID:            "qty-order",
		ExternalReferenceUID: "user-1",
		TotalAmount:          atomefin.Amount(5),
		PeriodType:           3,
		SubOrders: []payment.SubOrder{{
			SubOrderID:   "sub-1",
			MerchantName: "merchant",
			Amount:       atomefin.Amount(5),
			PeriodType:   &subPeriod,
		}},
		ExtendInfo: &payment.RequestExtendInfo{
			OrderType: payment.OrderTypeDigitalGoods,
			MainOrderExtendInfos: []payment.MainOrderExtendInfo{{
				MerchantName: "merchant",
				SkuInfos: []payment.SkuInfo{{
					SkuID:           "sku-1",
					SkuName:         "e-book",
					CategoryOneName: "digital",
					Quantity:        2,
					Amount:          5,
				}},
			}},
		},
	}
	body, err := atomefin.MarshalSigning(req)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, want := range []string{`"quantity":2`, `"periodType":1`} {
		if !strings.Contains(string(body), want) {
			t.Errorf("body missing %q: %s", want, body)
		}
	}
}
