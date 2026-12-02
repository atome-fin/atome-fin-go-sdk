package virtualaccount

import "testing"

// validateVirtualAccountRequest is retained for source compatibility only.
func TestRetainedValidateVirtualAccountRequest_Definition(t *testing.T) {
	if err := validateVirtualAccountRequest(&VirtualAccountRequest{}); err == nil {
		t.Error("validateVirtualAccountRequest(empty) = nil; want error")
	}
}
