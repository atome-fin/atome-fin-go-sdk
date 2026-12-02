package refund

import "testing"

// validateRefund is retained for source compatibility only; Refund
// does not call it.
func TestRetainedValidateRefund_Definition(t *testing.T) {
	if err := validateRefund(&RefundParam{}); err == nil {
		t.Error("validateRefund(empty) = nil; want error")
	}
}
