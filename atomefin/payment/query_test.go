package payment_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/atome-fin/atome-fin-go-sdk/atomefin"
	"github.com/atome-fin/atome-fin-go-sdk/atomefin/payment"
)

// ---------- Happy paths ----------

func TestQueryAuth_Success(t *testing.T) {
	var gotPath, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok","data":{"requestId":"r-1","currency":"IDR","authOrderId":"AUTH-1","totalAmount":1500000,"status":"SUCCESS"}}`))
	}))
	defer srv.Close()

	c := mustClient(t, srv)
	resp, err := payment.New(c).QueryAuth(context.Background(), "r-1", "u-1")
	if err != nil {
		t.Fatalf("QueryAuth: %v", err)
	}
	if !resp.IsTerminal() {
		t.Error("expected terminal response")
	}
	if resp.Data.AuthOrderID != "AUTH-1" {
		t.Errorf("AuthOrderID = %q", resp.Data.AuthOrderID)
	}
	if gotPath != "/query-auth" {
		t.Errorf("path = %q, want /query-auth", gotPath)
	}
	// Alphabetical canonical → externalReferenceUid before requestId.
	if gotQuery != "externalReferenceUid=u-1&requestId=r-1" {
		t.Errorf("RawQuery = %q, want externalReferenceUid=u-1&requestId=r-1", gotQuery)
	}
}

func TestQueryCapture_Success(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		if r.URL.Path != "/query-capture" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok","data":{"requestId":"c-1","orderId":"O-1","currency":"IDR","totalAmount":1500000,"status":"SUCCESS","authOrderId":"AUTH-1"}}`))
	}))
	defer srv.Close()

	c := mustClient(t, srv)
	resp, err := payment.New(c).QueryCapture(context.Background(), "c-1", "u-1")
	if err != nil {
		t.Fatalf("QueryCapture: %v", err)
	}
	if !resp.IsTerminal() {
		t.Error("expected terminal response")
	}
	if resp.Data.OrderID != "O-1" {
		t.Errorf("OrderID = %q", resp.Data.OrderID)
	}
	if gotQuery != "externalReferenceUid=u-1&requestId=c-1" {
		t.Errorf("RawQuery = %q, want externalReferenceUid=u-1&requestId=c-1", gotQuery)
	}
}

func TestQueryVoidAuth_Success(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		if r.URL.Path != "/query-voidAuth" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok","data":{"requestId":"v-1","externalReferenceUid":"u-1","authOrderId":"AUTH-1","status":"SUCCESS"}}`))
	}))
	defer srv.Close()

	c := mustClient(t, srv)
	resp, err := payment.New(c).QueryVoidAuth(context.Background(), "v-1", "u-1")
	if err != nil {
		t.Fatalf("QueryVoidAuth: %v", err)
	}
	if !resp.IsTerminal() {
		t.Error("expected terminal response")
	}
	if gotQuery != "externalReferenceUid=u-1&requestId=v-1" {
		t.Errorf("RawQuery = %q, want externalReferenceUid=u-1&requestId=v-1", gotQuery)
	}
}

// ---------- Pass-through — Query* sends whatever it is given ----------

// The SDK does not validate request fields; the gateway owns the
// required/maxLength rules. Empty and over-long values must reach the
// wire so the partner sees the gateway's canonical error.

func TestQuery_PassesEmptyAndLongParamsThrough(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok"}`))
	}))
	defer srv.Close()

	svc := payment.New(mustClient(t, srv))
	longID := strings.Repeat("a", 65)

	for name, fn := range map[string]func() error{
		"QueryAuth":     func() error { _, e := svc.QueryAuth(context.Background(), longID, ""); return e },
		"QueryCapture":  func() error { _, e := svc.QueryCapture(context.Background(), longID, ""); return e },
		"QueryVoidAuth": func() error { _, e := svc.QueryVoidAuth(context.Background(), longID, ""); return e },
		"QueryReAuth":   func() error { _, e := svc.QueryReAuth(context.Background(), longID, ""); return e },
	} {
		if err := fn(); err != nil {
			t.Fatalf("%s: %v; want pass-through", name, err)
		}
		if !strings.Contains(gotQuery, "requestId="+longID) {
			t.Errorf("%s: RawQuery = %q; want long requestId transmitted", name, gotQuery)
		}
		if !strings.Contains(gotQuery, "externalReferenceUid=") {
			t.Errorf("%s: RawQuery = %q; want empty externalReferenceUid transmitted", name, gotQuery)
		}
	}
}

// ---------- Nil-service safety ----------

func TestQuery_NilService(t *testing.T) {
	var svc *payment.Service
	if _, err := svc.QueryAuth(context.Background(), "r", "u"); err == nil {
		t.Error("QueryAuth on nil service must error")
	}
	if _, err := svc.QueryCapture(context.Background(), "r", "u"); err == nil {
		t.Error("QueryCapture on nil service must error")
	}
	if _, err := svc.QueryVoidAuth(context.Background(), "r", "u"); err == nil {
		t.Error("QueryVoidAuth on nil service must error")
	}
}

// ---------- 4xx surfaces APIError ----------

func TestQueryAuth_4xxBecomesAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		_, _ = w.Write([]byte(`{"code":"NOT_FOUND","message":"unknown requestId"}`))
	}))
	defer srv.Close()

	c := mustClient(t, srv)
	_, err := payment.New(c).QueryAuth(context.Background(), "r-missing", "u-1")
	var ae *atomefin.APIError
	if !errors.As(err, &ae) {
		t.Fatalf("err = %v; want *APIError", err)
	}
	if ae.Code != atomefin.CodeNotFound {
		t.Errorf("Code = %q, want NOT_FOUND", ae.Code)
	}
}
