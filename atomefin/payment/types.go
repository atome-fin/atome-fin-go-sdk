package payment

import "github.com/atome-fin/atome-fin-go-sdk/atomefin"

// This file hosts the shared sub-types used by the AuthRequest /
// CaptureRequest / *Response shapes. Per the spec:
//
//   - No interface{} or map[string]any anywhere on the public surface.
//   - Money fields are bare int64; required money fields never use
//     ,omitempty (so legitimate zero-deltas serialise).
//   - JSON tags are byte-for-byte from the spec (lowerCamelCase).
//   - Time fields stay int64 ms-since-epoch on the wire — no time.Time
//     in the JSON struct.
//
// Sub-types are grouped by concern: SubOrder + SubOrderExtendInfo;
// the request-side extendInfo deep tree (RequestExtendInfo through
// ShippingAddress); AccountChanges; the installment plan tree; the
// response-side extendInfo shapes (separate AuthExtendInfoResp and
// CaptureExtendInfoResp per Q23).

// ---------- SubOrder ----------

// PaymentOrderType is the order business line (Grab integration).
type PaymentOrderType string

const (
	OrderTypeTransport    PaymentOrderType = "TRANSPORT"
	OrderTypeGrabFood     PaymentOrderType = "GRAB_FOOD"
	OrderTypeGrabMart     PaymentOrderType = "GRAB_MART"
	OrderTypeDigitalGoods PaymentOrderType = "DIGITAL_GOODS"
	OrderTypeDineOut      PaymentOrderType = "DINE_OUT"
	OrderTypeExpress      PaymentOrderType = "EXPRESS"
)

// IsValid reports whether t is one of the spec-defined order types.
func (t PaymentOrderType) IsValid() bool {
	switch t {
	case OrderTypeTransport, OrderTypeGrabFood, OrderTypeGrabMart,
		OrderTypeDigitalGoods, OrderTypeDineOut, OrderTypeExpress:
		return true
	}
	return false
}

// CreditProfile is an integration-agreed JSON risk-control payload
// (opaque string on the wire).
type CreditProfile string

// SubOrder is one merchant-dimension entry inside an Auth / Capture
// request body. Per the spec's MerchantSubOrder schema (and the
// FullMerchantSubOrder / FoodAuthMerchantSubOrder overlays):
//
//   - GRAB_MART plan: MerchantID + Amount. Auth/reAuth:
//     SubOrderID + MerchantID + Amount. Capture adds MerchantName.
//   - GRAB_FOOD plan: Amount only, exactly one entry. Auth/reAuth:
//     SubOrderID + MerchantID + Amount. Capture adds MerchantName.
//   - DIGITAL_GOODS plan: Amount only, exactly one entry.
//     Auth/capture/reAuth: SubOrderID + MerchantName + Amount;
//     MerchantID and MerchantCategory are optional.
//   - DINE_OUT plan: MerchantID + Amount, exactly one entry.
//     Auth/capture/reAuth: SubOrderID + MerchantID + MerchantName +
//     MerchantCategory + Amount.
//   - TRANSPORT / EXPRESS: Amount only, exactly one entry.
//   - /payment-precheck: every field is optional.
//
// Per 2026-11-19, the order-level PeriodType is the only tenor source.
// SubOrder.PeriodType is optional; when sent on /auth, /capture, or
// /reAuth it must match the order-level value or the gateway rejects
// the request with PARAMS_WRONG.
//
// The gateway requires /capture SubOrders to mirror /auth (same items,
// order, and amounts); the SDK transmits the struct unchanged.
//
// SKU-level detail lives under
// RequestExtendInfo.MainOrderExtendInfos[].SkuInfos, NOT here.
type SubOrder struct {
	// SubOrderID is partner-generated and must be unique within a request.
	// Required for GRAB_MART, GRAB_FOOD, DIGITAL_GOODS, and DINE_OUT
	// on /auth and /capture.
	SubOrderID string `json:"subOrderId,omitempty"`
	// MerchantID links this sub-order to a merchant (or driver for
	// legacy transport integrations). Required for GRAB_MART and
	// DINE_OUT on plan/auth/capture, and for GRAB_FOOD auth/capture.
	MerchantID string `json:"merchantId,omitempty"`
	// MerchantName is the merchant display name. Required on capture
	// for GRAB_MART and GRAB_FOOD, and on auth/capture/reAuth for
	// DIGITAL_GOODS and DINE_OUT.
	MerchantName string `json:"merchantName,omitempty"`
	// MerchantCategory is the merchant category. Required for DINE_OUT
	// on auth/capture/reAuth; optional otherwise.
	MerchantCategory string `json:"merchantCategory,omitempty"`
	// MerchantJoinedDate is the merchant onboarding date; optional in
	// all scenarios per spec.
	MerchantJoinedDate string `json:"merchantJoinedDate,omitempty"`
	// Amount is the sub-order (merchant) total in minor units.
	Amount atomefin.Amount `json:"amount"`
	// PeriodType is optional; the order-level PeriodType is the only
	// tenor source. On /auth, /capture, and /reAuth, when sent it must
	// equal the order-level value or the gateway rejects the request.
	PeriodType *int `json:"periodType,omitempty"`
}

// SkuInfo is one SKU line item under
// MainOrderExtendInfo.SkuInfos (spec's SkuInfo /
// MartAuthCaptureSkuInfo / FoodAuthSkuInfo / DigitalGoodsSkuInfo /
// DigitalGoodsAuthCaptureSkuInfo / DineOutSkuInfo /
// DineOutAuthCaptureSkuInfo). Amount is required whenever SkuInfos
// are sent. GRAB_MART and GRAB_FOOD require SkuID; DIGITAL_GOODS
// additionally requires SkuName and CategoryOneName; DINE_OUT
// additionally requires SkuName, CategoryID, and CategoryCodes.
// Quantity is optional on /payment-plan, but required for
// DIGITAL_GOODS and DINE_OUT on /auth, /capture, and /reAuth.
type SkuInfo struct {
	SkuID           string   `json:"skuId,omitempty"`
	SkuName         string   `json:"skuName,omitempty"`
	CategoryID      string   `json:"categoryId,omitempty"`
	CategoryOneName string   `json:"categoryOneName,omitempty"`
	CategoryCodes   []string `json:"categoryCodes,omitempty"`
	// Quantity is required for DIGITAL_GOODS and DINE_OUT on /auth,
	// /capture, and /reAuth; optional on /payment-plan.
	Quantity int             `json:"quantity,omitempty"`
	Amount   atomefin.Amount `json:"amount,omitempty"`
}

// MainOrderExtendInfo is the per-merchant extension block under
// extendInfo.mainOrderExtendInfos[]. Spec's MainOrderExtendInfo
// requires skuInfos when the array is present. merchantId is required
// for GRAB_MART, GRAB_FOOD auth/capture, and DINE_OUT;
// merchantName is required for DIGITAL_GOODS auth/capture.
type MainOrderExtendInfo struct {
	MerchantID string `json:"merchantId,omitempty"`
	// MerchantName is the merchant display name; Atome stores it for
	// later display (bills, transaction detail). Required for
	// DIGITAL_GOODS auth/capture; optional otherwise.
	MerchantName string    `json:"merchantName,omitempty"`
	SkuInfos     []SkuInfo `json:"skuInfos,omitempty"`
}

// ---------- Request-side extendInfo deep tree ----------

// Platform is `extendInfo.deviceInfo.platform`. Closed enum per spec.
type Platform string

// Platform values defined by the spec.
const (
	PlatformAndroid Platform = "ANDROID"
	PlatformIOS     Platform = "IOS"
)

// IsValid reports whether p is one of the spec-defined platforms.
// Forward-compat: unknown values round-trip opaquely so a future spec
// addition does not break decoding (callers can still compare strings).
func (p Platform) IsValid() bool {
	return p == PlatformAndroid || p == PlatformIOS
}

// RequestExtendInfo is the top of the request-side extendInfo tree.
// Per the spec's AuthCaptureExtendInfoBase overlays, /auth and
// /capture carry: orderType, creditProfile, deviceInfo, address.
// GRAB_MART, GRAB_FOOD, DIGITAL_GOODS, and DINE_OUT additionally
// carry mainOrderExtendInfos; TRANSPORT and EXPRESS carry riskInfo,
// and DINE_OUT uses tripMetadata.pickupLocation.
type RequestExtendInfo struct {
	// OrderType is the Grab order business line (TRANSPORT, GRAB_FOOD, …).
	// Required by the spec on /auth and /capture.
	OrderType PaymentOrderType `json:"orderType"`

	// CreditProfile is an integration-agreed JSON risk-control payload.
	// Required by the spec on /auth and /capture.
	CreditProfile CreditProfile `json:"creditProfile"`

	// DeviceInfo describes the device originating the request.
	// Required by the spec on /auth and /capture.
	DeviceInfo *DeviceInfo `json:"deviceInfo"`

	// Address is the user's shipping address. Required on /auth and
	// /capture. PII — DESIGN.md §10 redaction list.
	Address *Address `json:"address"`

	// RiskInfo carries partner-side risk signals. Driver and trip
	// fields apply to TRANSPORT and EXPRESS orders; DINE_OUT uses
	// tripMetadata.pickupLocation.
	RiskInfo *PaymentRiskInfo `json:"riskInfo,omitempty"`

	// MainOrderExtendInfos carries SKU detail per merchant.
	// Required for GRAB_MART, DIGITAL_GOODS, and DINE_OUT on all
	// stages; required for GRAB_FOOD auth/capture; omit for
	// TRANSPORT and EXPRESS.
	MainOrderExtendInfos []MainOrderExtendInfo `json:"mainOrderExtendInfos,omitempty"`
}

// DeviceInfo describes the originating device.
// Required by the spec on /auth and /capture.
type DeviceInfo struct {
	Platform Platform       `json:"platform"`
	GPS      *GeoPoint      `json:"gps,omitempty"`
	Device   *DeviceProfile `json:"device"`
	// WifiList is optional per the 2026-10-13 spec change; when an
	// entry is sent, its ssid is required.
	WifiList  []WifiAP   `json:"wifiList,omitempty"`
	IPAddress *IPAddress `json:"ipAddress,omitempty"`
}

// GeoPoint is a (longitude, latitude, time) triple. The spec models
// all three values as optional strings in PlatformDeviceInfo (time may
// be null when both longitude and latitude are omitted); omitempty
// keeps a partially-filled sample from emitting `""`, which would
// violate the spec's minLength/pattern constraints.
type GeoPoint struct {
	Longitude string `json:"longitude,omitempty"`
	Latitude  string `json:"latitude,omitempty"`
	Time      string `json:"time,omitempty"` // Unix-ms as a string
}

// DeviceProfile holds device fingerprint fields.
// Most fields are PII — DESIGN.md §10 redaction list.
type DeviceProfile struct {
	DeviceID            string     `json:"deviceId,omitempty"`
	GoogleAdvertisingID string     `json:"googleAdvertisingId,omitempty"`
	IDFA                string     `json:"idfa,omitempty"`
	IDFV                string     `json:"idfv,omitempty"`
	UTDID               string     `json:"utdid,omitempty"` // PII; optional per spec
	IsRoot              *bool      `json:"isRoot"`
	AndroidID           string     `json:"androidId,omitempty"` // PII
	Build               *BuildInfo `json:"build,omitempty"`
}

// BuildInfo is the device's android.os.Build snapshot. Every field is
// optional per the 2026-10-08 spec change to PlatformDeviceInfo.
type BuildInfo struct {
	Board        string `json:"board,omitempty"`
	Brand        string `json:"brand,omitempty"`
	CPUABI       string `json:"cpuAbi,omitempty"`
	Device       string `json:"device,omitempty"`
	Manufacturer string `json:"manufacturer,omitempty"`
	Model        string `json:"model,omitempty"`
	Product      string `json:"product,omitempty"`
}

// WifiAP is one Wi-Fi access point seen by the device.
// SSID is PII; emit `[]` not `null` when slice empty (R8).
type WifiAP struct {
	SSID string `json:"ssid"` // PII
}

// IPAddress carries the device's reported IPs. Both fields are optional
// per the 2026-10-08 spec change to PlatformDeviceInfo.
// Strings are not parsed; partner responsibility to pass valid values.
type IPAddress struct {
	EthIP  string `json:"ethIp,omitempty"`
	TrueIP string `json:"trueIp,omitempty"`
}

// Address is the user's shipping address.
// Every field is PII per DESIGN.md §10.
// Spec-required on /auth and /capture.
type Address struct {
	ShippingAddress *ShippingAddress `json:"shippingAddress"`
	ShippingName    string           `json:"shippingName"`    // PII
	ShippingPhoneNo string           `json:"shippingPhoneNo"` // PII
}

// ShippingAddress is the structured address sub-object.
type ShippingAddress struct {
	State    string `json:"state,omitempty"`
	City     string `json:"city"`
	District string `json:"district,omitempty"`
	Address1 string `json:"address1"`
	Address2 string `json:"address2,omitempty"`
}

// PaymentRiskInfo is the auth/capture riskInfo block.
type PaymentRiskInfo struct {
	DriverInfo   *DriverInfo   `json:"driverInfo,omitempty"`
	TripMetadata *TripMetadata `json:"tripMetadata,omitempty"`
}

// DriverInfo carries transport driver signals.
type DriverInfo struct {
	AverageRating *float64 `json:"averageRating,omitempty"`
	IsVerified    *bool    `json:"isVerified,omitempty"`
}

// TripMetadata carries transport / express trip context, and the
// DINE_OUT pickup location.
type TripMetadata struct {
	EstimatedDistance float64 `json:"estimatedDistance,omitempty"`
	PickupLocation    string  `json:"pickupLocation,omitempty"`
}

// ---------- AccountChanges ----------

// AccountChanges is the credit-change vector populated when an
// auth/capture/void mutates the user's account state.5
// pins the canonical 11-field shape.
//
// All *Change fields are SIGNED int64 deltas — negatives must round-trip
// (a refund event reduces UsedCredit; the test corpus exercises at
// least one negative delta per R10). Required money fields use bare
// `json:"name"` (no ,omitempty) so a legitimate zero delta serialises.
//
// PreviousStatus is **position-scoped**: it accepts
// only NORMAL / ACCOUNT_BLOCKED_OVERDUE / ACCOUNT_BLOCKED.
// `ACCOUNT_CLOSED` is valid for CurrentStatus only. Use
// IsValidPreviousStatus / IsValidCurrentStatus to enforce this at the
// call site; unknown values still round-trip opaquely per the
// forward-compat rule.
type AccountChanges struct {
	Version              int64                  `json:"version"` // Unix-ms
	ExternalReferenceUID string                 `json:"externalReferenceUid"`
	PreviousStatus       atomefin.AccountStatus `json:"previousStatus"`
	CurrentStatus        atomefin.AccountStatus `json:"currentStatus"`

	TotalCreditChange     atomefin.Amount `json:"totalCreditChange"`
	UsedCreditChange      atomefin.Amount `json:"usedCreditChange"`
	FrozenCreditChange    atomefin.Amount `json:"frozenCreditChange"`
	AvailableCreditChange atomefin.Amount `json:"availableCreditChange"`
	OverpaidAmountChange  atomefin.Amount `json:"overpaidAmountChange"`
	LateFeeAmountChange   atomefin.Amount `json:"lateFeeAmountChange"`
	InterestAmountChange  atomefin.Amount `json:"interestAmountChange"`
}

// IsValidPreviousStatus reports whether s is a valid AccountChanges
// previousStatus. ACCOUNT_CLOSED is REJECTED here (a closed account
// cannot have been the prior state for an account-mutation event).
//
// Distinct from "unknown enum" semantics: this returns false for
// ACCOUNT_CLOSED specifically; for forward-compat, partners that see
// an unknown literal in production should escalate it to QA rather
// than silently accept it. Use this function at validation time, not
// at decode time.
func IsValidPreviousStatus(s atomefin.AccountStatus) bool {
	switch s {
	case atomefin.AccountStatusNormal,
		atomefin.AccountStatusBlockedOverdue,
		atomefin.AccountStatusBlocked:
		return true
	}
	return false
}

// IsValidCurrentStatus reports whether s is a valid AccountChanges
// currentStatus. Unlike PreviousStatus, this DOES accept
// ACCOUNT_CLOSED.
func IsValidCurrentStatus(s atomefin.AccountStatus) bool {
	switch s {
	case atomefin.AccountStatusNormal,
		atomefin.AccountStatusBlockedOverdue,
		atomefin.AccountStatusBlocked,
		atomefin.AccountStatusClosed:
		return true
	}
	return false
}

// ---------- Installment plan tree ----------

// InstallmentDetail is one row of a per-sub-order installment schedule.
// All money fields are minor units (R10/R12 corpus applies).
type InstallmentDetail struct {
	SubOrderID      string          `json:"subOrderId,omitempty"`
	TotalTenor      int             `json:"totalTenor"`
	CurrentTenor    int             `json:"currentTenor"`
	RepayAmount     atomefin.Amount `json:"repayAmount"`
	PrincipalAmount atomefin.Amount `json:"principalAmount"`
	InterestAmount  atomefin.Amount `json:"interestAmount"`
	BillID          string          `json:"billId"`
	BillDate        string          `json:"billDate"`
	DueDate         string          `json:"dueDate"`
}

// InstallmentPlan is one tenor option for a sub-order.
type InstallmentPlan struct {
	TotalTenor          int                 `json:"totalTenor"`
	OrderRepayAmount    atomefin.Amount     `json:"orderRepayAmount"`
	OrderInterestAmount atomefin.Amount     `json:"orderInterestAmount"`
	InstallmentDetails  []InstallmentDetail `json:"installmentDetails"`
}

// SubOrderInstallmentPlans is the response-side wrapper used in
// AuthorizationData.SubOrderInstallmentPlans and
// PaymentResult.SubOrderInstallmentPlans.
type SubOrderInstallmentPlans struct {
	SubOrderID string `json:"subOrderId,omitempty"`
	// MerchantID echoes the request merchant for GRAB_MART / GRAB_FOOD
	// per MartAuthCaptureSubOrderInstallmentPlans /
	// FoodAuthCaptureSubOrderInstallmentPlans. Optional for TRANSPORT.
	MerchantID       string            `json:"merchantId,omitempty"`
	MerchantName     string            `json:"merchantName,omitempty"`
	OrderAmount      atomefin.Amount   `json:"orderAmount"`
	InstallmentPlans []InstallmentPlan `json:"installmentPlans"`
}

// ---------- Response-side extendInfo ----------

// AuthExtendInfoResp is the AUTH-time response extendInfo.
type AuthExtendInfoResp struct {
	ReapplyTime *int64 `json:"reapplyTime,omitempty"` // Unix-ms
}

// CaptureExtendInfoResp is the CAPTURE-time response extendInfo
// . Carries a NESTED `agreement.agreementUrl` plus
// `reapplyTime`.
//
// **Distinct from AuthExtendInfoResp** — see Q23.
type CaptureExtendInfoResp struct {
	ReapplyTime *int64        `json:"reapplyTime,omitempty"` // Unix-ms (Q15)
	Agreement   *AgreementRef `json:"agreement,omitempty"`
}

// AgreementRef is the nested agreement object inside
// CaptureExtendInfoResp.
type AgreementRef struct {
	// AgreementURL is the financing agreement PDF URL. Generated
	// asynchronously after capture succeeds — nullable/omitted per
	// spec until ready; nil means "not generated yet", distinct from
	// empty string.
	AgreementURL *string `json:"agreementUrl,omitempty"` // PII per Q14
}
