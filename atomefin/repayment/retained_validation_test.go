package repayment

import "testing"

// validateRepayment is retained for source compatibility only.
func TestRetainedValidateRepayment_Definition(t *testing.T) {
	if err := validateRepayment(&RepaymentParam{}); err == nil {
		t.Error("validateRepayment(empty) = nil; want error")
	}
}
