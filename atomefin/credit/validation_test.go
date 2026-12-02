package credit_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/atome-fin/atome-fin-go-sdk/atomefin"
	"github.com/atome-fin/atome-fin-go-sdk/atomefin/credit"
	"github.com/atome-fin/atome-fin-go-sdk/atomefin/encrypt"
)

// Credit endpoints leave every request-field rule to the gateway:
// required fields, maxLength bounds, enum membership, and cross-field
// rules are transmitted as-is. Only a nil request (or nil service) is
// rejected locally.

func TestCredit_NilRequestsRejected(t *testing.T) {
	c := mustClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))
	svc := credit.New(c)
	ctx := context.Background()

	if _, err := svc.SubmitApplication(ctx, nil); err == nil {
		t.Error("SubmitApplication(nil) must error")
	}
	if _, err := svc.ModifyApplicationInfo(ctx, nil); err == nil {
		t.Error("ModifyApplicationInfo(nil) must error")
	}
	if _, err := svc.CloseAccount(ctx, nil); err == nil {
		t.Error("CloseAccount(nil) must error")
	}
	if _, err := svc.BalanceHistory(ctx, nil); err == nil {
		t.Error("BalanceHistory(nil) must error")
	}
}

func TestCredit_PassesMalformedFieldsThrough(t *testing.T) {
	var gotPath, gotQuery string
	c := mustClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.RawQuery
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok"}`))
	})))
	svc := credit.New(c)
	ctx := context.Background()

	long := strings.Repeat("a", 65)
	if _, err := svc.ModifyApplicationInfo(ctx, &credit.CreditApplicationChangeParam{
		RequestID: long,
		Email:     long,
		ExtendInfo: &credit.CreditApplicationChangeExtendInfo{
			Language: credit.Language("zh"),
		},
	}); err != nil {
		t.Fatalf("ModifyApplicationInfo: %v; want pass-through", err)
	}
	if gotPath != "/modify-application-info" {
		t.Errorf("path = %q", gotPath)
	}

	if _, err := svc.CloseAccount(ctx, &credit.CloseAccountParam{RequestID: long}); err != nil {
		t.Fatalf("CloseAccount: %v; want pass-through", err)
	}

	if _, err := svc.QueryResult(ctx, long); err != nil {
		t.Fatalf("QueryResult: %v; want pass-through", err)
	}
	if !strings.Contains(gotQuery, "externalReferenceUid="+long) {
		t.Errorf("RawQuery = %q; want long uid transmitted", gotQuery)
	}

	if _, err := svc.QueryInformationResult(ctx, "", ""); err != nil {
		t.Fatalf("QueryInformationResult: %v; want pass-through", err)
	}

	if _, err := svc.BalanceHistory(ctx, &credit.BalanceHistoryParams{
		Type:  credit.BalanceHistoryType("UNKNOWN"),
		Start: -1,
		Count: 51,
	}); err != nil {
		t.Fatalf("BalanceHistory: %v; want pass-through", err)
	}
}

func TestSubmitApplication_PassesMalformedFieldsThrough(t *testing.T) {
	atomeEncryptKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey atome: %v", err)
	}
	signKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey sign: %v", err)
	}
	var gotPlain []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/credit-application" {
			t.Errorf("path = %q", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		plain, derr := encrypt.Unmarshal(r.Header.Get(encrypt.EncryptHeaderName), string(body), atomeEncryptKey)
		if derr != nil {
			t.Errorf("decrypt: %v", derr)
			return
		}
		gotPlain = plain
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok"}`))
	}))
	defer srv.Close()

	c, err := atomefin.New(
		atomefin.WithBaseURL(srv.URL),
		atomefin.WithPrivateKeyPEM(pemForRSA(t, signKey)),
		atomefin.WithEncryptAtomePublicCertPEM(pubPEMForRSA(t, &atomeEncryptKey.PublicKey)),
	)
	if err != nil {
		t.Fatalf("atomefin.New: %v", err)
	}
	ctx := context.Background()

	_, err = credit.New(c).SubmitApplication(ctx, &credit.CreditApplicationParam{
		RequestID:            strings.Repeat("a", 65),
		ExternalReferenceUID: "",
		MobileNumber:         "",
		Email:                "",
		Country:              credit.Country("PH"),
		ExtendInfo:           &credit.CreditApplicationExtendInfo{},
	})
	if err != nil {
		t.Fatalf("SubmitApplication: %v; want pass-through", err)
	}
	if !strings.Contains(string(gotPlain), `"country":"PH"`) {
		t.Errorf("plaintext = %s; want unvalidated country", gotPlain)
	}
}

func TestSubmitInformation_PassesEmptyBodyThrough(t *testing.T) {
	atomeEncryptKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey atome: %v", err)
	}
	signKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey sign: %v", err)
	}
	var gotPlain []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		plain, derr := encrypt.Unmarshal(r.Header.Get(encrypt.EncryptHeaderName), string(body), atomeEncryptKey)
		if derr != nil {
			t.Errorf("decrypt: %v", derr)
			return
		}
		gotPlain = plain
		_, _ = w.Write([]byte(`{"code":"SUCCESS","message":"ok","data":{"jumpUrl":"https://x"}}`))
	}))
	defer srv.Close()

	c, err := atomefin.New(
		atomefin.WithBaseURL(srv.URL),
		atomefin.WithPrivateKeyPEM(pemForRSA(t, signKey)),
		atomefin.WithEncryptAtomePublicCertPEM(pubPEMForRSA(t, &atomeEncryptKey.PublicKey)),
	)
	if err != nil {
		t.Fatalf("atomefin.New: %v", err)
	}
	if _, err := credit.New(c).SubmitInformation(context.Background(), &credit.CreditInformationParam{}); err != nil {
		t.Fatalf("SubmitInformation: %v; want pass-through", err)
	}
	if !strings.Contains(string(gotPlain), `"requestId":"`) {
		t.Errorf("plaintext = %s; want auto-minted requestId", gotPlain)
	}
}
