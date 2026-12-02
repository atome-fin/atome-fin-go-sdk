package payment

import (
	"testing"

	"github.com/atome-fin/atome-fin-go-sdk/atomefin"
)

// These white-box tests keep the retained validators compiled and
// behavior-stable. Production paths deliberately do not call them.

func TestRetainedValidators_Definitions(t *testing.T) {
	if err := validateAuthRequest(&AuthRequest{}); err == nil {
		t.Error("validateAuthRequest(empty) = nil; want error")
	}
	if err := validateCaptureRequest(&CaptureRequest{}); err == nil {
		t.Error("validateCaptureRequest(empty) = nil; want error")
	}
	if err := validateReAuthRequest(&ReAuthRequest{}); err == nil {
		t.Error("validateReAuthRequest(empty) = nil; want error")
	}
	if err := validateVoidAuthRequest(&VoidAuthRequest{}); err == nil {
		t.Error("validateVoidAuthRequest(empty) = nil; want error")
	}
	if err := validatePaymentPlanRequest(&PaymentPlanRequest{}); err == nil {
		t.Error("validatePaymentPlanRequest(empty) = nil; want error")
	}
	if err := validatePaymentPreCheckRequest(&PaymentPreCheckRequest{}); err == nil {
		t.Error("validatePaymentPreCheckRequest(empty) = nil; want error")
	}
	if err := validateQueryParams("", ""); err == nil {
		t.Error("validateQueryParams(empty) = nil; want error")
	}
}

func TestRetainedHelpers_Definitions(t *testing.T) {
	if err := validateCheckoutAmounts(1, 0, nil); err == nil {
		t.Error("validateCheckoutAmounts(zero) = nil; want error")
	}
	if err := validateCaptureReAuthAmounts(1, []atomefin.Amount{0}); err == nil {
		t.Error("validateCaptureReAuthAmounts(zero) = nil; want error")
	}
	if err := validatePlanSubOrders(OrderTypeTransport, nil); err == nil {
		t.Error("validatePlanSubOrders(empty) = nil; want error")
	}
	if err := validateAuthCaptureSubOrders(OrderTypeTransport, nil); err == nil {
		t.Error("validateAuthCaptureSubOrders(empty) = nil; want error")
	}
	if err := validateCaptureSubOrders(OrderTypeTransport, nil); err == nil {
		t.Error("validateCaptureSubOrders(empty) = nil; want error")
	}
	if err := validateFoodMartAuthSubOrder(SubOrder{}); err == nil {
		t.Error("validateFoodMartAuthSubOrder(empty) = nil; want error")
	}
	if err := validatePlanMainOrderExtendInfos(OrderTypeGrabMart, nil); err == nil {
		t.Error("validatePlanMainOrderExtendInfos(empty) = nil; want error")
	}
	if err := validateAuthCaptureMainOrderExtendInfos(OrderTypeGrabMart, nil); err == nil {
		t.Error("validateAuthCaptureMainOrderExtendInfos(empty) = nil; want error")
	}
	if err := validateRequiredSKUInfos(nil, "test"); err == nil {
		t.Error("validateRequiredSKUInfos(empty) = nil; want error")
	}
}
