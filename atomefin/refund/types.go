package refund

import (
	"github.com/atome-fin/atome-fin-go-sdk/atomefin"
	"github.com/atome-fin/atome-fin-go-sdk/atomefin/payment"
	"github.com/atome-fin/atome-fin-go-sdk/atomefin/repayment"
)

// OrderType is the Grab order business line accepted by /refund.
type OrderType = payment.PaymentOrderType

const (
	OrderTypeTransport    = payment.OrderTypeTransport
	OrderTypeGrabFood     = payment.OrderTypeGrabFood
	OrderTypeGrabMart     = payment.OrderTypeGrabMart
	OrderTypeDigitalGoods = payment.OrderTypeDigitalGoods
	OrderTypeDineOut      = payment.OrderTypeDineOut
	OrderTypeExpress      = payment.OrderTypeExpress
)

// RefundParam is the POST /refund request body. v0.2.
//
// The shape mirrors capture's idempotency + sub-order-list pattern:
// `requestId` is the partner's idempotency key; `orderId` identifies
// the captured order being refunded; `subOrders` enumerates which
// lines (and how much of each) to refund.
type RefundParam struct {
	// RequestID is partner-generated; max 64 chars. Idempotency key.
	RequestID string `json:"requestId"` // max 64
	// ExternalReferenceUID is the partner's user identifier; matches
	// the /capture that originated OrderID.
	ExternalReferenceUID string `json:"externalReferenceUid"`
	// OrderID is the Atome order identifier from the original POST
	// /capture response (`data.orderId`). Per spec: refund is always
	// issued against a captured order.
	OrderID string `json:"orderId"`
	// RefundAmount is the total refund value in minor units.
	// The SDK does not compare it with the sub-order amounts; the
	// gateway owns that rule.
	RefundAmount atomefin.Amount `json:"refundAmount"`
	// SubOrders enumerates which sub-order lines to refund and how
	// much of each. Required, non-empty. Renamed v0.2.3 from
	// `SubOrderRefunds` to match the 2026-05-06 spec snapshot.
	SubOrders []SubOrderRefundRequest `json:"subOrders"`
	// ExtendInfo carries refund scenario information (RefundExtendInfo);
	// orderType drives the gateway-side scenario rules on subOrders.
	ExtendInfo *RefundExtendInfo `json:"extendInfo"`
}

// RefundExtendInfo is the refund scenario block (spec's
// RefundExtendInfo). OrderType is required.
type RefundExtendInfo struct {
	// OrderType is the Grab order business line. Required per spec.
	OrderType OrderType `json:"orderType"`
}

// SubOrderRefundRequest is one line in RefundParam.SubOrders.
//
// Renamed v0.2.3: per-line `RefundAmount` (`json:"refundAmount"`) →
// `Amount` (`json:"amount"`) to match the 2026-05-06 spec snapshot's
// SubOrderRefundRequest component.
type SubOrderRefundRequest struct {
	// SubOrderID identifies the line — must match a SubOrderID that
	// was on the original /capture. Optional per spec.
	SubOrderID string `json:"subOrderId,omitempty"`
	// MerchantID is required for GRAB_MART. It is optional for
	// GRAB_FOOD, TRANSPORT, DIGITAL_GOODS, DINE_OUT, and EXPRESS;
	// when sent for those scenarios it is not validated and is echoed
	// in the refund result.
	MerchantID string `json:"merchantId,omitempty"`
	// MerchantName is the merchant display name. Optional per spec
	// (GRAB_MART sends it; echoed back on the refund result line).
	MerchantName string `json:"merchantName,omitempty"`
	// Quantity is the number of units being refunded for this line.
	Quantity int `json:"quantity,omitempty"`
	// Amount is the per-line refund value in minor units.
	Amount atomefin.Amount `json:"amount"`
}

// RefundResponse is the POST /refund (and /query-refund) outer
// envelope. Same Code / Message / Data shape as the payment
// responses; the inner data type is RefundResult.
type RefundResponse struct {
	Code    atomefin.Code `json:"code"`
	Message string        `json:"message"`
	Data    *RefundResult `json:"data,omitempty"`
}

// IsTerminal reports whether the response carries a terminal Status.
// Nil-safe.
func (r *RefundResponse) IsTerminal() bool {
	if r == nil || r.Data == nil {
		return false
	}
	return r.Data.Status.IsTerminal()
}

// IsProcessing reports whether the response is the async PROCESSING
// envelope. Nil-safe.
func (r *RefundResponse) IsProcessing() bool {
	if r == nil || r.Data == nil {
		return false
	}
	return r.Data.Status == atomefin.StatusProcessing
}

// RefundResult is the `data` body of RefundResponse.
type RefundResult struct {
	RequestID            string                            `json:"requestId"`
	CaptureRequestID     string                            `json:"captureRequestId"`
	RefundID             string                            `json:"refundId"`
	RefundAmount         atomefin.Amount                   `json:"refundAmount"`
	WaivedInterestAmount atomefin.Amount                   `json:"waivedInterestAmount,omitempty"`
	RefundDiscountAmount atomefin.Amount                   `json:"refundDiscountAmount,omitempty"`
	Status               atomefin.Status                   `json:"status"`
	FailureCode          atomefin.FailureCode              `json:"failureCode,omitempty"`
	Currency             atomefin.Currency                 `json:"currency"`
	SubOrders            []SubOrderRefundInfo              `json:"subOrders,omitempty"`
	AccountChanges       *repayment.CommerceAccountChanges `json:"accountChanges,omitempty"`
}

// SubOrderRefundInfo is one line in RefundResult.SubOrders —
// the merchant-dimension refund result. Mirrors the request's
// SubOrderRefundRequest; merchantId is required for GRAB_MART and
// echoed only when sent for the other scenarios.
type SubOrderRefundInfo struct {
	SubOrderID string `json:"subOrderId,omitempty"`
	MerchantID string `json:"merchantId,omitempty"`
	// MerchantName echoes the request's merchantName when sent.
	MerchantName string `json:"merchantName,omitempty"`
	Quantity     int    `json:"quantity,omitempty"`
	// TotalAmount is required per spec on every result line.
	TotalAmount          atomefin.Amount `json:"totalAmount"`
	PrincipalAmount      atomefin.Amount `json:"principalAmount,omitempty"`
	InterestAmount       atomefin.Amount `json:"interestAmount,omitempty"`
	DiscountAmount       atomefin.Amount `json:"discountAmount,omitempty"`
	OverpaidAmountChange atomefin.Amount `json:"overpaidAmountChange,omitempty"`
	// ExtendInfo is the spec's free-form per-line extension object.
	ExtendInfo map[string]any `json:"extendInfo,omitempty"`
}
