package bill

import "testing"

// The bill validators are retained for source compatibility only.
func TestRetainedBillValidators_Definitions(t *testing.T) {
	if err := validateBillsParams(&BillsParams{}); err == nil {
		t.Error("validateBillsParams(empty) = nil; want error")
	}
	if err := validateBillsUnpaidParams(&BillsUnpaidParams{}); err == nil {
		t.Error("validateBillsUnpaidParams(empty) = nil; want error")
	}
	if err := validateBillDetailParams(&BillDetailParams{}); err == nil {
		t.Error("validateBillDetailParams(empty) = nil; want error")
	}
}
