package credit

import "testing"

// The credit validators are retained for source compatibility only;
// live service methods no longer call them.
func TestRetainedCreditValidators_Definitions(t *testing.T) {
	if err := validateCreditApplication(&CreditApplicationParam{}); err == nil {
		t.Error("validateCreditApplication(empty) = nil; want error")
	}
	if err := validateCreditApplicationChange(&CreditApplicationChangeParam{}); err == nil {
		t.Error("validateCreditApplicationChange(empty) = nil; want error")
	}
	if err := validateCloseAccount(&CloseAccountParam{}); err == nil {
		t.Error("validateCloseAccount(empty) = nil; want error")
	}
	if err := validateBalanceHistoryParams(&BalanceHistoryParams{}); err == nil {
		t.Error("validateBalanceHistoryParams(empty) = nil; want error")
	}
}
