package transaction

import "testing"

// validateTransactionsParams is retained for source compatibility only.
func TestRetainedValidateTransactionsParams_Definition(t *testing.T) {
	if err := validateTransactionsParams(&TransactionsParams{}); err == nil {
		t.Error("validateTransactionsParams(empty) = nil; want error")
	}
}
