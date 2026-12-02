# Changelog

All notable changes to atome-fin-go-sdk will be documented in this
file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/);
this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html)
post-1.0. Pre-1.0 minor versions may break.

## [0.9.4] — 2026-12-02

Syncs the SDK to the upstream partner white-label `G` spec pinned as
`swagger-2026-12-02-e0745d3d.yaml`, covering the upstream changes from
2026-11-03 through 2026-12-02.

### Added

- **Three new consumption order types on payment and refund.**
  `payment.OrderTypeDigitalGoods` (`DIGITAL_GOODS`),
  `payment.OrderTypeDineOut` (`DINE_OUT`), and
  `payment.OrderTypeExpress` (`EXPRESS`) are accepted by
  `/payment-plan`, `/auth`, `/capture`, `/reAuth`, and `/refund`, and
  are mirrored as `refund.OrderTypeDigitalGoods` /
  `refund.OrderTypeDineOut` / `refund.OrderTypeExpress`.
  `PaymentOrderType.IsValid` recognises all six spec values.
- **Wider SKU / risk shapes documented in the type comments** — the
  existing `SubOrder`, `SkuInfo`, `MainOrderExtendInfo`,
  `PaymentRiskInfo`, and `TripMetadata` structs already carry every
  field the new scenarios use; no wire type changes were required.

### Changed

- **Client-side request-field validation removed.** Payment, refund,
  credit, repayment, bill, transaction, and virtual-account calls no
  longer reject requests for empty required fields, `maxLength`
  overruns, out-of-range enums, zero/negative amounts, sub-order
  counts, or cross-field sums. Structs are serialised verbatim and the
  gateway owns every request-shape rule. Remaining local errors are
  limited to unusable inputs: nil `*Client` / `*Service`, nil request
  pointers, and missing signer / encrypt configuration.
- **Legacy validator definitions retained for source compatibility.**
  The former package-private `validate*` helpers (payment, refund,
  credit, repayment, bill, transaction, and virtual account) remain in
  the codebase with their original signatures, but no service method
  calls them. Outbound requests still bypass all field validation;
  retaining the definitions only avoids breaking in-package references.
- **`DIGITAL_GOODS` / `DINE_OUT` SKU `quantity` is required on
  `/auth`, `/capture`, and `/reAuth`.** It remains optional on
  `/payment-plan`. The field already existed as
  `payment.SkuInfo.Quantity`; this is a documentation/requiredness
  alignment with no wire-type change.
- **Refund `subOrders[].merchantId` is optional for every single
  sub-order scenario** (`GRAB_FOOD`, `TRANSPORT`, `DIGITAL_GOODS`,
  `DINE_OUT`, `EXPRESS`). When sent for those scenarios it is not
  validated and is echoed in the refund result. `GRAB_MART` still
  requires a matching `merchantId`.
- **Order-level `periodType` is the only tenor source.**
  `subOrders[].periodType` is optional; on `/auth`, `/capture`, and
  `/reAuth`, a value that differs from the order-level `periodType` is
  rejected by the gateway with `PARAMS_WRONG`. The SDK continues to
  transmit the field verbatim and does not perform this comparison.
- **`/credit-information` `ocrResult` fields are optional.** `ocrGender`,
  `ocrReligion`, `ocrMaritalStatus`, `ocrProvince`, `ocrCity`,
  `ocrDistrict`, `manuallyRt`, `manuallyRw`, and `jobType` no longer
  have to be present; format checks still apply when a value is sent.
- **Credit financial-information enums updated to the values Grab
  uploads** (`manuallyEducation`, `monthlyIncome`, `jobIndustry`,
  `jobPosition`, `emergencyContact.relation`); these fields stay plain
  strings, so no caller change is needed.

## [0.9.3] — 2026-10-28

Syncs the SDK to the upstream partner white-label `G` spec pinned as
`swagger-2026-10-28-20f9be8f.yaml`.

### Changed

- **Renamed the user-tag screening endpoint to `POST /query-user-tag`.**
  Upstream renamed `POST /get-user-tag`; request and response bodies
  are unchanged. New canonical API:
  `credit.Service.QueryUserTag`, `credit.QueryUserTagParam`,
  `credit.QueryUserTagResponse`, and `credit.QueryUserTagResult`.
- **Backward-compatible aliases retained.** `credit.Service.GetUserTag`
  and the `GetUserTagParam` / `GetUserTagResponse` / `GetUserTagResult`
  type aliases keep existing callers compiling; they are marked
  deprecated in favor of the `QueryUserTag` names.

## [0.9.2] — 2026-10-23

Syncs the SDK to the upstream partner white-label `G` spec pinned as
`swagger-2026-10-23-34c75b4b.yaml`, covering the 2026-10-21 and
2026-10-23 upstream changes.

### Added

- **`Client`-side `POST /get-user-tag`.** New
  `credit.Service.GetUserTag` performs the spec's initial screening
  before `/credit-information`, using the same AES+RSA hybrid
  encryption envelope as the other credit POSTs. New
  `credit.GetUserTagParam`, `credit.GetUserTagResponse`,
  `credit.GetUserTagResult`, and `credit.UserTag` /
  `credit.UserTagStatus` enums (`NEW_USER` / `PRIOR_USER`,
  `APPROVE` / `REJECT`). `requestId` is auto-minted when empty;
  request-body checks remain gateway-owned.
- **Optional financial information on `applicationEssentialInfo`.**
  `credit.FinancialInformation` (embedded in both
  `CreditInformationEssentialInfo` and `ApplicationEssentialInfo`)
  exposes `emergencyContact` / `emergencyContact_2`,
  `workInformation`, `residential`, and `paymentInformation` with
  their typed nested shapes.
- **New `IndividualProfile` fields** — `manuallyEducation`,
  `motherMaidenName`, and `maritalStatus`.

### Changed

- **`livenessCheck` is optional for GKYC non-overlap users.** When
  present, `result`, `snapshotPhoto`, and the
  `livenessCheckResult01` / `02` / `03` fields are all optional;
  `result` and `snapshotPhoto` now carry `omitempty`.

## [0.9.1] — 2026-10-15

### Removed

- **Client-side validation for `POST /credit-information`.**
  `SubmitInformation` no longer rejects missing/invalid required
  fields, maxLengths, or enum values locally; every request-body
  check now belongs to the partner gateway. The method keeps only
  the encryption preflight (`checkConfigured`), the nil-receiver
  guard, and `requestId` auto-mint.

### Changed

- **Repinned to `swagger-2026-10-14-c6911fd0.yaml`.** The upstream
  spec dropped the `gps.longitude` / `gps.latitude` pattern and
  length constraints (the SDK did not enforce them on this path).

## [0.9.0] — 2026-10-13

Syncs the SDK to the upstream partner white-label `G` spec pinned as
`swagger-2026-10-13-24f1b0cc.yaml`.

### Added

- **OVO.HMAC (HMAC-SHA256) callback verification.** The 2026-10-12
  spec signs every Atome → partner callback with OVO.HMAC headers
  `client-id` / `time` / `signature` instead of RSA2
  `Authorization`; this period only `/<creditApplicationNotifyUrl>`
  is sent. New:
  - `sign.NewOVOHMACSigner` / `sign.NewOVOHMACVerifier` /
    `sign.OVOHMACCanonical` / `sign.OVOHMACKey` implementing the
    canonical from `docs/grab/credit-application-hmac-signing.md`
    (`{client-id}{time}{METHOD} {path}{base64RawStd(body)}`, key =
    `hex(sha256(secret))` as ASCII bytes), pinned to the Grab
    gateway self-test vector.
  - `callback.FromHMACSecret(clientID, secrets)` builds a Verifier
    in HMAC mode (multiple secrets supported for rotation); every
    callback handler then reads the three HMAC headers and rejects
    a mismatched `client-id`. RSA2 Verifiers keep working unchanged.
  - `callback.WithHMACTimeWindow` — opt-in replay window for
    OVO.HMAC callbacks (rejects a `time` header outside the
    configured tolerance, past or future, and non-epoch-millis
    values). Default is unchanged: no freshness check.
- **`Client.HeartBeatStatus`** returns the typed GET /heart-beat
  envelope (`code` / `message` / `data`) the spec defines;
  `HeartBeat` keeps its error-only signature.
- **`payment.MainOrderExtendInfo.MerchantName`** — the spec's
  optional `mainOrderExtendInfos[].merchantName` on /payment-plan,
  /auth, /capture and /reAuth.
- **`refund.SubOrderRefundRequest.MerchantName` /
  `refund.SubOrderRefundInfo.MerchantName`** — optional on the
  refund request line and echoed on the result line.
- **`credit.CreditApplicationParam.ApplicationEssentialInfo`** —
  the optional KYC payload the spec allows on /credit-application
  (the previously dead `ApplicationEssentialInfo` type is now
  wired; its livenessCheck / individualProfile turned optional per
  the spec's required list).
- **`transaction.TradePaymentInfo.TotalTenor` /
  `TradePaymentInfoDetail.TotalTenor`** and
  **`TradeRefundInfoDetail.Event`** response fields.
- Typed enums: `bill.RepaymentStatus` (REPAID / UNPAID /
  PARTIAL_REPAID), `bill.RepaymentEvent`, `transaction.RefundType`,
  `transaction.SubOrderRefundStatus`, `credit.CreditSceneType.IsValid`,
  `callback.AccountChangeEventType`, `callback.AccountChangeScene`;
  new codes `atomefin.CodeRefundableAmountInsufficient`,
  `CodeNonRefundableStatus`, `CodeAccountClosed`,
  `CodeInvalidPartner` and
  `atomefin.FailureRefundableAmountInsufficient`.

### Changed

- **`payment.GeoPoint` / `credit.GPSSample`** fields are optional
  (omitempty): the spec marks gps longitude/latitude/time optional,
  and emitting `""` violated its minLength/pattern constraints.
- **`payment.PlanSubOrder.Amount` and `payment.SkuInfo.Amount`**
  serialize with omitempty — every /payment-precheck sub-order
  field is optional per spec, and the FOOD /payment-plan SKU amount
  is optional. The precheck validator now skips amount minimums for
  unset amounts and only enforces the Σ subOrders == totalAmount
  rule when every sub-order carries an amount.
- **`payment.AgreementRef.AgreementURL` is `*string`** — the spec
  marks `agreementUrl` nullable/optional (generated asynchronously
  after capture); nil now distinguishes "not generated yet" from
  empty string.
- **`refund.SubOrderRefundInfo.TotalAmount`** lost its omitempty
  (required per spec); **`.ExtendInfo`** is a `map[string]any`
  (free-form object per spec — the previous empty struct dropped
  all keys). The three credit `extendInfo` placeholders
  (`CreditInformationResult`, `CreditApplicationResult`,
  `CreditApplicationCollectQueryResult`) are `map[string]any` for
  the same reason.
- **`bill.BillsResponseItem`** no longer declares a duplicate outer
  `currency` field that shadowed `Bill.Currency` and left it empty
  after decoding; `item.Currency` now resolves to the embedded
  Bill's populated field.
- **`bill.BillDetail`** matches the spec's required list (currency
  / bill / mainOrders / paginator no longer omitempty) and its
  legacy `orders` array is `[]map[string]any` (spec: untyped
  objects, Grab returns null). `bill.Bill.billStartDate` /
  `billEndDate` and both `Paginator` types are required per spec.
  `transaction.TransactionsData.currency` / `paginator`,
  `TradeDetail.currency` and `TradeBillDetail` status axes follow
  the same required-list fixes.
- **`callback.AccountChangeEvent`**: `event` / `scene` are typed
  enums and `amountChange` is `*atomefin.Amount` (the spec uses an
  explicit 0 to signal a failed CIRCLED_LIST_CREDIT_BOOST, which a
  non-pointer zero value could not distinguish from "absent").
  `IsSuccess` is deprecated in favour of `HasIdentity` (the body
  has no `code` field).
- **`deviceInfo.wifiList` is now optional** on `/credit-information`
  (`credit.DeviceInfo.WifiList`) and on `/auth`, `/capture`, `/reAuth`
  (`payment.DeviceInfo.WifiList`). The credit client-side validator no
  longer requires at least one entry; an entry's `ssid` stays required.
  `WifiList` now serializes with `omitempty`, so an unset list is
  omitted instead of emitted as `null`.
- Validators tightened to spec maxlengths: /refund `orderId` (32),
  `externalReferenceUid` (64); /query-refund and the payment
  query-* family `externalReferenceUid` (64). Credit-side `sceneType`
  now enforces its closed enum.

### Removed

- **`transaction.TradeRepaymentInfo.RepaidPrincipalAmount` /
  `RepaidInterestAmount`** and **`transaction.TradeBillDetail.GracePeriod`**
  — not in the spec (list lines carry the amount only; the
  assembler does not copy gracePeriod).
- `refund.SubOrderRefundExtendInfo`, and the credit extendInfo
  placeholder structs, replaced by `map[string]any` as above.

### Deprecated

- `callback.CreditInformationHandler` — the G spec defines no
  credit-information callback path; results arrive via GET
  /credit-information-result polling.

### Fixed

- **`Client.HeartBeatStatus`** now decodes its `data` object with
  `json.Decoder.UseNumber`, so numeric values in the free-form
  `/heart-beat` payload are preserved as `json.Number` instead of
  losing precision through `float64`.

## [0.8.14] — 2026-10-10

Syncs the SDK to the upstream partner white-label `G` spec pinned as
`swagger-2026-10-10-26390c3f.yaml`.

### Changed

- **`PlatformDeviceInfo.device.deviceId` is now optional** on
  `/credit-information`, `/auth`, `/capture`, and `/reAuth`. The
  credit client-side validator no longer requires it, and `DeviceID`
  serializes with `omitempty` in the credit and payment device
  structs. `device.isRoot` remains required.
- The optional-field set introduced in `0.8.13` is confirmed to apply
  to `/credit-information` and `/reAuth`, not `/credit-application`.

## [0.8.13] — 2026-10-09

Syncs the SDK to the upstream partner white-label `G` spec pinned as
`swagger-2026-10-09-3e49968b.yaml`.

### Changed

- **`/reAuth` and `/capture` minimum amounts** now enforce each
  `subOrders[].amount >= 1 × tenor` (`periodType`), and no longer
  enforce the `/payment-precheck` / `/payment-plan` / `/auth`
  order-level `>= 20,000 IDR` floor for `periodType = 3`.
- **`PlatformDeviceInfo` optional fields** on `/credit-application`,
  `/auth`, and `/capture`: `device.googleAdvertisingId`,
  `device.build` (and each `build.*` field), and `ipAddress` (and
  `ethIp` / `trueIp`) are now optional. The credit client-side
  validator no longer requires them, and the Go structs serialize
  them with `omitempty`. `device.deviceId` remains required.

### Known drift

- **`/<creditApplicationNotifyUrl>` callback signature** moves from
  RSA2 (`Authorization`) to **OVO.HMAC (HMAC-SHA256)** headers
  `client-id` / `time` / `signature`, and the swagger notes the
  signature is verified at the gateway boundary.
  `callback.CreditApplicationHandler` still verifies the RSA2
  `Authorization` header; HMAC verification support is pending the
  upstream signing-canonical definition and secret provisioning.

## [0.8.12] — 2026-09-30

Syncs the SDK to the upstream partner white-label `G` spec pinned as
`swagger-2026-09-29-5adb11c6.yaml`.

### Changed

- **`refund.RefundParam.CaptureRequestID`** is renamed to
  **`OrderID`** and serialized as `orderId` (the Atome order ID from
  the original `/capture` response) instead of `captureRequestId`.
- **Poll helpers no longer return a bare `context.Canceled` /
  `context.DeadlineExceeded`** when the caller's `ctx` ends first. The
  error is now `*atomefin.TransportError{Op: "poll"}` reading e.g.
  `atomefin: transport poll /capture: caller context done after 0
  round(s), 0s elapsed (cancelled or deadlined outside the SDK): context
  canceled`, plus the `context.Cause` when one was set.
  `errors.Is(err, context.Canceled)` / `errors.Is(err,
  context.DeadlineExceeded)` still hold; only `err == context.Canceled`
  style comparisons need updating to `errors.Is`.
- Poll `TransportError.URL` is now the polled endpoint (`/auth`,
  `/capture`, `/refund`, `/repayment-request`) instead of the fixed
  `payment.PollUntilTerminal`, which remains the value for the plain
  `payment.PollUntilTerminal` helper.
- **SDK version metadata** reports `0.8.12`.

## [0.8.11] — 2026-09-29

### Added

- **Polling logs** — `AuthPollUntilTerminal`, `CapturePollUntilTerminal`,
  `RefundPollUntilTerminal` and `RepaymentPollUntilTerminal` now log
  through the client's `WithLogger` logger. Each non-terminal round logs
  `atomefin: poll round` at Debug (`op`, `request_id`, `round`, `code`,
  `message`, `status`, `next_delay`, `elapsed`); the loop exit logs once
  with `reason`: `terminal` (Info), or `business_rejection`,
  `max_wait_exceeded`, `parent_context_done`, `request_error` (Warn).
- **`payment.PollTrace`**, **`payment.PollUntilTerminalOrRejected`** and
  **`payment.IsSyncRejection`** — partner-driven polling loops get the
  same log lines, and stop on synchronous business rejections the same
  way the built-in helpers do (pass a nil rejection probe to only log).
- **`docs/POLLING.md`** — polling configuration, log fields, and a
  troubleshooting table keyed by the exit `reason`.

### Fixed

- **`refund.RefundPollUntilTerminal`** and
  **`repayment.RepaymentPollUntilTerminal`** stop immediately with
  `*atomefin.BusinessRejectionError` on synchronous rejections such as
  `REFUNDABLE_AMOUNT_INSUFFICIENT`, `NON_REFUNDABLE_STATUS` or
  `ACCOUNT_CLOSED`. They previously treated the missing `data.status` as
  in-progress and re-submitted until `PollOptions.MaxWait`. Callers that
  treated a polling timeout as "still processing" should add a
  `BusinessRejectionError` branch.
- **Synchronous rejection detection** (all four poll helpers) now also
  covers envelopes whose `data` is absent or an empty object `{}`, not
  only `data: null`.
- **SDK version metadata** reports `0.8.11`.

## [0.8.10] — 2026-09-28

### Fixed

- **`atomefin.WithTimeout`** now applies its deadline independently to
  every HTTP retry attempt. It previously created one context around the
  entire retry loop, so a timeout or other retriable failure on the first
  attempt could leave no budget for later attempts and surface as
  `transport sleep: context deadline exceeded`.
- **`atomefin.WithRetry`** fills omitted status and transport-error
  callbacks with their defaults, avoiding a panic when configuring only
  `MaxAttempts` or backoff values. Explicit callbacks remain unchanged.
- **Polling helpers** now enforce `PollOptions.MaxWait` during in-flight
  requests and backoff sleeps, stop before another call after expiry, and
  return an error wrapping `context.DeadlineExceeded` on polling timeout.
- **Response-body read retries** now cover transient failures such as
  unexpected EOF and per-attempt timeouts. Response size limits, caller
  cancellation, and non-retryable HTTP statuses still stop immediately.
  Each attempt's timeout context is released before the next backoff.
- **`atomefin.WithKeyID`** now works regardless of its position relative
  to `WithPrivateKeyPEM` or `WithSigner`. The last explicit value wins,
  including an empty value, without mutating a caller-owned signer.
- **SDK version metadata** now reports `0.8.10` in `Version()` and the
  default User-Agent instead of the stale `0.8.2` value.

## [0.8.9] — 2026-09-25

### Added

- **`atomefin.BusinessRejectionError`** — identifies HTTP 200 envelopes
  that synchronously reject a request with a non-`SUCCESS` business code
  and no `data` object, such as `USER_CREDIT_LIMIT_INSUFFICIENT`.

### Changed

- **`payment.AuthPollUntilTerminal`** and
  **`payment.CapturePollUntilTerminal`** stop immediately on synchronous
  business rejections instead of treating them as async `PROCESSING`
  outcomes and polling until `MaxWait`.

## [0.8.8] — 2026-09-24

Syncs the SDK to the upstream partner white-label `G` spec pinned as
`swagger-2026-09-24-efd93c9c.yaml`.

### Added

- **`payment.PaymentPlanDataExtendInfo.RecommendedTenor`** —
  recommended installment tenor returned on both `mode=ask` and
  `mode=get`.

## [0.8.7] — 2026-09-21

Syncs the SDK to the upstream partner white-label `G` spec pinned as
`swagger-2026-09-21-429c4255.yaml`.

### Added

- **`bill.BillMainOrder.OrderType`** — echoes the originating capture
  order type, including TRANSPORT.
- **`transaction.TradePaymentInfo.OrderType`** and
  **`TradePaymentInfoDetail.OrderType`** — echoes the originating
  capture order type.

## [0.8.6] — 2026-09-16

Syncs the SDK to the upstream partner white-label `G` spec pinned as
`swagger-2026-09-16-fb645bcf.yaml`.

### Added

- **`payment.SubOrder.MerchantName`** is now required for GRAB_MART and
  GRAB_FOOD `/capture`; client-side validation rejects empty values.
- Payment and refund transaction sub-orders expose `merchantId` and
  optional `merchantName`.

### Changed

- **Pinned spec** — `swagger-2026-09-16-fb645bcf.yaml` replaces
  `swagger-2026-09-14-be8ba7c8.yaml`.
- Transaction payment/refund sub-order responses use `merchantId`
  instead of `mainOrderId`.

## [0.8.5] — 2026-09-14

Syncs the SDK to the upstream partner white-label `G` spec pinned as
`swagger-2026-09-14-be8ba7c8.yaml`.

### Added

- **`transaction.TransactionsParams.MainOrderID`** — optional
  `GET /transactionDetail` seller-order filter.
- Optional merchant display names on payment plans, bill lines, and
  merchant extension entries.
- **`bill.Bill.Currency`**, **`BillDetail.Orders`**, and integer
  `RepaymentDetail.RepaymentTime` fields from the live bill payload.

### Changed

- **Pinned spec** — `swagger-2026-09-14-be8ba7c8.yaml` replaces
  `swagger-2026-09-14-fe2f6080.yaml`.
- **Transaction list DTOs** — payment rows use `paymentRequestId`
  instead of `captureRequestId`; refund rows use `paymentRequestId`
  and add `refundType`; list sub-orders use `mainOrderId` instead of
  `merchantId`.
- **Transaction detail DTOs** — repayment detail adds
  `lateFeeAmountChange`; sub-orders use `mainOrderId`.
- **Repayment DTOs** — principal/interest write-off fields replace
  the removed late-fee write-off field.

## [0.8.4] — 2026-09-14

Syncs the SDK to the upstream partner white-label `G` spec pinned as
`swagger-2026-09-14-fe2f6080.yaml`.

### Added

- **`payment.PaymentPlanMode`** — `ask` generates a new plan and
  checkout session; `get` retrieves the cached plan.
- **`payment.PaymentPlanRequest.SessionID`** — optional body-side
  checkout session for `mode=get`; the `sessionid` header is preferred.
- **`transaction.TradePaymentInfoDetail.ExtendInfo`** — carries the
  asynchronous financing agreement URL on `GET /transactionDetail`.

### Changed

- **Pinned spec** — `swagger-2026-09-14-fe2f6080.yaml` replaces
  `swagger-2026-09-14-160032ca.yaml`.
- **`payment.PaymentPlanRequest.Mode`** — now required by the spec.
  `mode=get` accepts the `sessionid` header or body `sessionId`.

## [0.8.3] — 2026-09-14

Syncs the SDK to the upstream partner white-label `G` spec pinned as
`swagger-2026-09-14-160032ca.yaml`.

### Changed

- **Pinned spec** — `swagger-2026-09-14-160032ca.yaml` replaces
  `swagger-2026-09-07-dde88827.yaml`.
- **`bill.BillMainOrder.PeriodType`** — changes from `string` to
  `int` to match `GET /billDetail` `mainOrders[].periodType`.

## [0.8.2] — 2026-09-08

Syncs the SDK to the upstream partner white-label `G` spec pinned as
`swagger-2026-09-07-d0d2f50d.yaml`.

### Added

- **`payment.ReAuth`** / **`ReAuthRequest`** / **`ReAuthResponse`** —
  `POST /reAuth` creates a new authorization after `/voidAuth` while
  reusing original rates; synchronous terminal result and no callback.
- **`payment.QueryReAuth`** — idempotent `GET /query-reAuth`.
- **`virtualaccount.Service`** — `POST /va/getList` and
  `POST /va/vaCodeByBank` with typed bank codes and VA responses.
- Checkout minimum-amount validation for IDR `periodType` 1 and 3.
- **`credit.CreditInformationEssentialInfo.LivenessCheck`** — required
  for the non-overlap (`NON_OVERLAP`) request shape.
- **`credit.PlatformInformation.LatestGkycTimeStamp`**,
  `UserFlag`, and `SCDUserLevel` — platform risk and KYC identifiers.

### Changed

- **Pinned spec** — `swagger-2026-09-07-d0d2f50d.yaml` replaces
  `swagger-2026-08-17-1e38547f.yaml`.
- **Repayment event enum** — `ATOME_REPAYMENT` and
  `OVERPAID_REPAYMENT` are valid events.
- **`/credit-information`** — now supports the full non-overlap and
  overlap request shapes. Non-overlap requires `livenessCheck`,
  `individualProfile`, and `platformInformation.latestGkycTimeStamp`;
  overlap sends `platformInformation` only.

### Removed

- **`payment.Riplay`** / **`RiplayRequest`** / **`RiplayResponse`** and
  `/payment-plan` `riplayInfoList` — RIPLAY is now a fixed, Atome-provided
  URL and has no API response shape in the 2026-09-07 spec.
- **`credit.CreditApplicationParam.ApplicationEssentialInfo`** — the
  full application-essential payload moved to `/credit-information`.

## [0.8.1] — 2026-08-17

Syncs the SDK to the upstream **GrabPayLater** Partner API spec
(white-label `G`, pinned `swagger-2026-08-17-1e38547f.yaml`). Checkout
moves from SKU-on-subOrder to **merchant-dimension** `subOrders` plus
`extendInfo.mainOrderExtendInfos[].skuInfos[]`.

Minor bump (honest semver): request / response shapes and client-side
validation rules change in ways that require partner call-site updates.

### Added

- **`payment.SkuInfo`** / **`payment.MainOrderExtendInfo`** — SKU
  detail now lives under `extendInfo.mainOrderExtendInfos[]` on
  `/payment-plan`, `/auth`, and `/capture`.
- **`payment.PaymentPlanDataExtendInfo.SessionID`** — Atome-issued
  checkout session (`data.extendInfo.sessionId`, max 64, valid 2h);
  pass it as the `sessionid` header on `POST /auth`.
- **`payment.RiplayInfo`** / **`riplayInfoList`** — per-tenor
  disclosure URLs on the `/payment-plan` response.
- **`refund.RefundParam.ExtendInfo`** — required `orderType` on
  `POST /refund`.
- **`bill.BillDetailParams`** / **`BillDetailWithParams`** — optional
  `/billDetail` query pagination (`start`, `count`, max 50).
- **`transaction.TradeBillDetail`** — optional `gracePeriod`,
  `status`, `repaymentStatus`, `overdueStatus`, `discounts` on
  `/transactionDetail` bill rows.
- **`payment.Riplay`** / **`RiplayRequest`** / **`RiplayResponse`** —
  `POST /riplay` returns the RIPLAY contract URL for a selected
  tenor (`sessionId` + `externalReferenceUid` + `tenor`).

### Changed

- **Pinned spec** — `internal/spec/testdata/swagger-2026-08-17-1e38547f.yaml`
  replaces `swagger-2026-07-20-792f74c1.yaml`.
- **`bill.BillDetail.MainOrders`** — replaces `orders`; each
  `BillMainOrder` adds optional capture `merchantId` / `subOrderId`
  (omit for TRANSPORT). `mainOrderId` is not used.
- **`transaction.TradeSubOrder`** / **`TradeSubOrderDetail`** —
  add optional `merchantId`; `subOrderId` is optional (omit for
  TRANSPORT).
- **`payment.SubOrder`** / **`payment.PlanSubOrder`** — merchant
  rollup only (`subOrderId`, `merchantId`, `merchantName`,
  `merchantCategory`, `merchantJoinedDate`, `amount`, `periodType`).
  `skuId` / `quantity` / `categoryId` / `categoryOneName` /
  `categoryCodes` / `spuId` / `discounts` are no longer on
  `subOrders[]`.
- **`payment.PaymentOrderType`** — `SPECIALIZED_DELIVERY` removed;
  closed set is `TRANSPORT` / `GRAB_FOOD` / `GRAB_MART`.
- **`POST /payment-plan`** — `sessionid` request header is no longer
  required (still forwarded when set). Session is returned on the
  response.
- **`POST /payment-precheck`** — `subOrders`, `extendInfo`, and
  `extendInfo.orderType` are optional (all sub-order fields are
  optional when sent).
- **Scenario validation** — GRAB_FOOD / TRANSPORT require exactly one
  sub-order; GRAB_MART `/payment-plan` requires `merchantId` +
  `mainOrderExtendInfos`; GRAB_FOOD / GRAB_MART `/auth` `/capture`
  require `mainOrderExtendInfos`.
- **`device.utdid`** and credit **`deviceInfo.gps`** are optional.
- **`credit.LivenessCheck`** — `livenessCheckResult01/02/03` are
  optional (spec required set is `result` + `snapshotPhoto`).
- **`bill.BillUnpaid`** — all spec-required fields emit at zero
  (no `omitempty`).
- **Spec walker** — resolves `oneOf` / `anyOf` / `allOf` so mock
  `WithSpecValidation` follows the August scenario overlays.

### Migration

```go
// /payment-plan — no sessionid header; SKUs under extendInfo
plan, _ := payment.New(c).PaymentPlan(ctx, &payment.PaymentPlanRequest{
    ExternalReferenceUID: "user-1",
    TotalAmount:          1500000,
    SubOrders: []payment.PlanSubOrder{{
        MerchantID: "merchant-1", Amount: 1500000, // MART; FOOD/TRANSPORT: amount only
    }},
    ExtendInfo: &payment.CheckoutExtendInfo{
        OrderType: payment.OrderTypeGrabMart,
        MainOrderExtendInfos: []payment.MainOrderExtendInfo{{
            MerchantID: "merchant-1",
            SkuInfos:   []payment.SkuInfo{{SkuID: "sku-1", Amount: 1500000}},
        }},
    },
})
session := plan.Data.ExtendInfo.SessionID

// /auth — sessionid header from plan; SKUs under extendInfo
_, _ = payment.New(c).Auth(ctx, &payment.AuthRequest{
    ExternalReferenceUID: "user-1",
    TotalAmount:          1500000,
    PeriodType:           3,
    SubOrders: []payment.SubOrder{{
        SubOrderID: "so-1", MerchantID: "merchant-1", Amount: 1500000,
    }},
    ExtendInfo: &payment.RequestExtendInfo{
        OrderType:     payment.OrderTypeGrabMart,
        CreditProfile: `{"score":720}`,
        MainOrderExtendInfos: []payment.MainOrderExtendInfo{{
            MerchantID: "merchant-1",
            SkuInfos:   []payment.SkuInfo{{SkuID: "sku-1", Amount: 1500000}},
        }},
        // deviceInfo + address still required
    },
    Sessionid: session,
})

// /refund — extendInfo.orderType required
_, _ = refund.New(c).Refund(ctx, &refund.RefundParam{
    CaptureRequestID:     "CAP-1",
    ExternalReferenceUID: "user-1",
    RefundAmount:         1500000,
    SubOrders:            []refund.SubOrderRefundRequest{{Amount: 1500000, MerchantID: "merchant-1"}},
    ExtendInfo:           &refund.RefundExtendInfo{OrderType: "GRAB_MART"},
})
```

### Verification

- Pinned spec SHA256 prefix `1e38547f` matches the local upstream
  source at `open-api-document/directories/white-label/G/swagger.yaml`.
- `go test ./...` green.

## [0.8.0] — 2026-07-20

Syncs the SDK to the upstream **GrabPayLater** Partner API spec
(white-label `G`, pinned `swagger-2026-07-20-792f74c1.yaml`). This
release targets the Grab integration surface: `/grabpaylater` gateway
prefix, commerce-domain `subOrders` on checkout endpoints, and the
July 2026 credit / payment schema deltas.

Minor bump (honest semver): request / response shapes, environment
constants, and client-side validation rules change in ways that
require partner call-site updates.

### Added

- **`payment.PaymentPlanRequest.Sessionid`** — required HTTP header
  on `POST /payment-plan` (mirrors `/auth`; `json:"-"`, emitted via
  `WithRequestHeader`).
- **`payment.PaymentOrderType`** — `TRANSPORT` / `GRAB_FOOD` /
  `GRAB_MART` / `SPECIALIZED_DELIVERY`; surfaced on checkout
  `extendInfo.orderType`.
- **`payment.CreditProfile`** — opaque JSON string on checkout /
  auth `extendInfo.creditProfile`.
- **`payment.SubOrder` commerce fields** — `skuId`, `categoryId`,
  `categoryOneName`, `merchantId` (required); `merchantName`,
  `categoryCodes`, `spuId` (optional). `creatorId` was removed from
  the upstream sub-order schemas on 2026-07-20.
- **`payment.PlanSubOrder`** — same commerce field set as `SubOrder`
  for `/payment-precheck` and `/payment-plan`.
- **`payment.PaymentPreCheckDataExtendInfo.ReapplyTime`** — Unix-ms
  retry hint on `RISK_REJECT`.
- **`credit.CreditInformationEssentialInfo`** / **`CreditInformationOCRResult`**
  — required on `POST /credit-information`.
- **`credit.LivenessCheck`** — required on `POST /credit-application`
  (`result`, `snapshotPhoto`).
- **`credit.CreditSceneType`** / **`PlatformInformation.SceneType`** —
  UI entry-point discriminator (replaces `userCreditScore`).
- **`atomefin.CodeRiskReject`** — typed code constant for payment
  plan / pre-check risk declines.
- **`docs/CERTIFICATES.md`** — signing vs encrypt key-pair reference
  for the Grab integration.
- **`atomefin/payment/suborder_validate.go`** — shared sub-order
  client-side guards.

### Changed

- **Pinned spec** — `internal/spec/testdata/swagger-2026-07-20-792f74c1.yaml`
  replaces `swagger-2026-05-06-7025b2d2.yaml`.
- **`atomefin.Environment`** — `EnvPre` →
  `https://id-api-pre.apaylater.net/grabpaylater`;
  `EnvProd` → `https://api.atome.id/grabpaylater`.
- **`payment.PaymentPreCheckRequest`** — drops wire `currency` and
  `requestId` (idempotency key is client-side only, `json:"-"`).
  `SubOrders` now uses `PlanSubOrder` (commerce fields required).
- **`payment.PaymentPreCheckResponse.IsEligible()`** — eligibility is
  `code == SUCCESS` (no longer a boolean `eligible` field).
- **`payment.PaymentPreCheckResponse` data shape** — `availableCredit`
  + `data.extendInfo.reapplyTime` (replaces prior `eligible` /
  top-level `reapplyTime` layout).
- **`credit.CreditInformationParam`** — `mobileNumber` +
  `applicationEssentialInfo.ocrResult.fullName` required; `eventType`
  removed from the wire shape.
- **`credit.CreditApplicationParam` validation** — `livenessCheck`
  required; `PlatformInformation` no longer carries
  `userCreditScore`.
- **`credit.OCRResult`** — field renames per spec (`manuallyExpiredDate`,
  `manuallyCitizenship`, `manuallyRt`, `manuallyRw`).
- **`repayment.RepaymentEvent.IsValid()`** — only `NORMAL` is enum-
  valid (spec trimmed `ATOME_REPAYMENT` / `OVERPAID_REPAYMENT` from
  the closed set; values still round-trip opaquely on decode).
- **Encrypt AES external vector** — `external_aes_plaintext.txt` /
  `external_aes_body.txt` updated to the new `/credit-information`
  plaintext shape.
- **`qa/testdata/*`** — payment pre-check / plan fixtures and credit
  request fixtures brought in line with the pinned spec.

### Removed

- **`atomefin.EnvTest`** — test-environment constant dropped; only
  `EnvPre` (联调) and `EnvProd` remain. Partners on a custom gateway
  continue to use `WithBaseURL`.
- **`credit.CreditInformationParam.EventType`** — field removed from
  the request struct (the `credit.EventType` type remains for forward-
  compat decode of historical payloads).
- **`PlatformInformation.UserCreditScore`** — removed from the public
  struct (risk signals move to `creditProfile` / partner-agreed JSON).
- **Spec coverage for `POST /<creditInformationNotifyUrl>`** — endpoint
  removed from the upstream spec; `callback.CreditInformationHandler`
  is retained for partners who already mounted the webhook.

### Migration

```go
// Environment — drop EnvTest; paths now use /grabpaylater
c, _ := atomefin.New(
    atomefin.WithEnvironment(atomefin.EnvPre), // was EnvTest for sandbox
    // ...
)

// /payment-precheck — no currency in body; commerce subOrders required
_, err := payment.New(c).PaymentPreCheck(ctx, &payment.PaymentPreCheckRequest{
    ExternalReferenceUID: "user-1",
    TotalAmount:          1500000,
    SubOrders: []payment.PlanSubOrder{{
        SubOrderID: "so-1", SkuID: "sku-1",
        CategoryID: "cat-1", CategoryOneName: "Food",
        MerchantID: "merchant-1",
        Amount: 1500000, Quantity: 1,
    }},
    ExtendInfo: &payment.PreCheckExtendInfo{
        OrderType: payment.OrderTypeGrabFood,
    },
})
// Eligibility: resp.IsEligible()  (checks resp.Code == SUCCESS)

// /payment-plan — sessionid header required
_, err = payment.New(c).PaymentPlan(ctx, &payment.PaymentPlanRequest{
    RequestID: "r-1", ExternalReferenceUID: "user-1",
    TotalAmount: 1500000, Sessionid: "checkout-session",
    SubOrders: []payment.PlanSubOrder{{ /* same commerce fields */ }},
    ExtendInfo: &payment.CheckoutExtendInfo{
        OrderType: payment.OrderTypeGrabFood,
    },
})

// /auth + /capture — subOrders must include skuId/categoryId/…
authReq := &payment.AuthRequest{
    // ...
    SubOrders: []payment.SubOrder{{
        SubOrderID: "so-1", SkuID: "sku-1",
        CategoryID: "cat-1", CategoryOneName: "Food",
        MerchantID: "merchant-1",
        Amount: 1500000, Quantity: 1,
    }},
    ExtendInfo: &payment.RequestExtendInfo{
        OrderType: payment.OrderTypeGrabFood,
    },
    Sessionid: "checkout-session",
}

// /credit-information — mobileNumber + applicationEssentialInfo
info := &credit.CreditInformationParam{
    RequestID: "info-1", ExternalReferenceUID: "user-1",
    MobileNumber: "+6281298000000",
    Email: "u@example.com", Country: credit.CountryIndonesia,
    ApplicationEssentialInfo: &credit.CreditInformationEssentialInfo{
        IndividualProfile: &credit.CreditInformationIndividualProfile{
            OCRResult: &credit.CreditInformationOCRResult{FullName: "Jane"},
        },
    },
}

// /credit-application — livenessCheck required; no userCreditScore
app := &credit.CreditApplicationParam{
    // ...
    ApplicationEssentialInfo: &credit.ApplicationEssentialInfo{
        LivenessCheck: &credit.LivenessCheck{
            Result: "PASS", SnapshotPhoto: "<base64>",
            LivenessCheckResult01: "0.98",
            LivenessCheckResult02: "0.97",
            LivenessCheckResult03: "PASS",
        },
        IndividualProfile: &credit.IndividualProfile{
            IDType:       "KTP",
            IDFrontPhoto: "<base64>",
            OCRResult: &credit.OCRResult{
                IDNumber: "3173051234567890", FullName: "Jane",
                BirthPlace: "Jakarta", OCRReligion: "ISLAM",
                OCRGender: "WOMAN", ManuallyBirthDate: "1995-05-20",
                OCRProvince: "DKI Jakarta", OCRCity: "Jakarta Selatan",
                OCRDistrict: "Kebayoran Baru", JobType: "EMPLOYEE",
                ManuallyExpiredDate: "2099-12-31",
                ManuallyCitizenship: "WNI",
                ManuallyRt: "001", ManuallyRw: "002",
            },
        },
        PlatformInformation: &credit.PlatformInformation{
            SceneType: credit.SceneCheckoutPage,
            DeviceInfo: &credit.DeviceInfo{
                GPS: &credit.GPSSample{
                    Longitude: "106.827153",
                    Latitude: "-6.175392",
                    Time: "1620285931000",
                },
            },
        },
    },
}
```

### Verification

- Pinned spec SHA256 prefix `792f74c1` matches the local upstream
  source at `open-api-document/directories/white-label/G/swagger.yaml`.
- `go test ./...` green.
- `make test-spec-drift` — upstream URL check is best-effort; local
  pin is authoritative when the doc host is unreachable.

## [0.7.0] — 2026-05-07

Removes the dormant RSA-PSS signing scaffolding. Atome
engineering confirmed the gateway only supports **PKCS#1 v1.5**;
the spec's "Encrypt the signature with salt if necessary"
phrasing was reframed in v0.3
(`docs/internal/SIGN_VERIFY_ENCRYPT_REVIEW.md`) as referring to
the encrypt-cert pair on the two credit POSTs, not PSS. v0.1 —
v0.6 shipped opt-in `WithSaltedPSS` / `WithVerifierSaltedPSS`
options as forward-compat plumbing for the original PSS
reading; the options never had a partner caller. Dead options
invite partner confusion → real cost. Removed.

Minor bump (honest semver): removing public API is breaking
even when the API was dead. The default signing scheme is
unchanged — every call site that did NOT use `WithSaltedPSS`
continues to work verbatim.

### Removed

- **`sign.WithSaltedPSS(saltLen int) SignerOption`** — opt-in
  RSA-PSS signing flag.
- **`sign.WithVerifierSaltedPSS(saltLen int) VerifierOption`** —
  matching verifier-side flag.
- **`atomefin/sign/salt.go`** (the file).
- **`TestRSA2Signer_PSS_RoundTrip`** — round-trip test for the
  PSS variant.
- **`TestExternalVector_PSSDoesNotMatchPKCS1v15`** — pinned the
  default scheme by asserting a PSS verifier rejected a PKCS#1
  v1.5 signature; redundant once the only scheme is v1.5.
- PSS-related branches in `rsa2Signer` / `rsa2Verifier`
  (the `pss` / `saltLen` fields are gone).

### Closed

- **Q4 (signing scheme)** — REMOVED in `DESIGN.md` §13. Atome
  confirmed PKCS#1 v1.5 is the only supported scheme.
- **Q2b (PSS-salted variant separate cert exchange)** — MOOT
  in `DESIGN.md` §13. The Q was opened on the original PSS
  reading; v0.3's reframe + Atome's confirmation make it
  irrelevant. No second keypair, no separate cert exchange.

### Migration

```go
// before (v0.1 — v0.6, never useful in production)
signer, _ := sign.NewRSA2Signer(priv, sign.WithSaltedPSS(0))
verifier, _ := sign.NewRSA2Verifier(pub, sign.WithVerifierSaltedPSS(0))

// after (v0.7.0)
signer, _ := sign.NewRSA2Signer(priv)
verifier, _ := sign.NewRSA2Verifier(pub)
// default is — and always was — PKCS#1 v1.5; behaviour unchanged.
```

The openssl-anchored byte-equality vector
(`atomefin/sign/external_vector_test.go`) continues to pass
byte-equal against the v0.1 `external_*` PKCS#1 v1.5 fixture.

### Verification

- `grep -rn "PSS\|SaltedPSS\|SignPSS\|VerifyPSS"` across `*.go`
  and public docs returns 0 active-API references; the only
  remaining mentions are explicit "REMOVED in v0.7.0" /
  "MOOT" historical-context notes in `DESIGN.md` §1.3 / §4.2 /
  §13/Q4 / §13/Q2b and the package-doc explanation in
  `atomefin/sign/signer.go`.
- `make ci` green.

## [0.6.1] — 2026-05-07

Doc-only release. Renames the SDK's product framing from
"payment API" to "Partner API" to match the upstream spec
title (*Partner White-Label API (Draft)*). The SDK has covered
refund / bill / transaction / repayment / credit lifecycle
since v0.2 — "payment API" was a hangover from the v0.1
auth-capture-void surface and undersold the actual scope.

### Changed

- **`README.md`** — opening sentence now reads "Go client for
  the atome-fin Partner API" (was "atome-fin payment API").
  No other prose changes.
- **GitHub repository description** — updated via `gh repo edit`
  to match.

### Verification

`grep -ni "payment api\|payment sdk"` across the tree returns
0 hits outside `docs/internal/` and historical CHANGELOG
entries.

### What did NOT change

The Go API surface is unchanged: `atomefin/payment/` is still
the correct domain name for the auth/capture/void sub-package
(it's about the payment-flow domain, not the product); every
`payment.New(c)` / `payment.Service` / `payment.AuthRequest`
call site continues to compile verbatim. Sentences describing
specific payment operations (e.g. "payment authorization" in
SECURITY.md) and spec endpoint paths (`/payment-precheck`,
`/payment-plan`) are unchanged.

## [0.6.0] — 2026-05-07

Architect's Shelf A from PROJECT_REVIEW_2026-05-07. Closes the
two v0.5.0 deferrals (encrypted-POST idempotency, mock auto-
callback panic-isolation) and ships the convenience option +
shared-helper consolidation that the v0.5.0 CHANGELOG promised
but didn't fully implement.

### Added

- **`atomefin.WithAtomeCerts(signing, encrypting AtomeCertSource)`** —
  convenience option wrapping the four individual cert
  options (`WithPrivateKeyPEM`, `WithAtomePublicCertPEM`,
  `WithEncryptPrivateKeyPEM`, `WithEncryptAtomePublicCertPEM`).
  Each `AtomeCertSource` carries `PartnerPriv` + `AtomePub` PEM
  bytes; empty fields skip the matching option (signing-only
  Clients pass an empty `encrypting` source). The four
  individual options stay supported and recommended for
  partners loading cert blobs from independent sources (KMS,
  files, env).
- **`mock.WithIdempotencyDecryptKey(privPEM)`** — teaches the
  v0.5 idempotency cache how to extract `requestId` from
  encrypted POST bodies on `/credit-information` /
  `/credit-application`. The Server unwraps the per-request
  AES key, decrypts, parses `requestId` from the plaintext,
  and uses `(method, path, requestId)` as the cache key.
  Off by default — encrypted POSTs bypass the cache when this
  option is not set, preserving v0.5.0 behaviour. Closes the
  v0.5.0 deferred item from V0.5_DESIGN.md §4.

### Fixed

- **Mock auto-callback panic isolation** — a partner-side
  callback handler that panics during `ServeHTTP` no longer
  propagates the panic into the SDK request pipeline.
  `fireCallbackInProcess` now wraps the handler dispatch in
  `defer`/`recover()` and surfaces the recovered panic via
  `tb.Errorf` so a misbehaving handler is visible at test time
  without breaking the inbound request. Mirrors the
  `Client.safeObsRequest` pattern around Observer hooks.
- **Shared sign-helper consolidation** —
  `atomefin/mock/sign_helper.go`'s new private `signBodyWithPEM(ctx, body, privPEM)`
  is the single source of the PEM-load → signer-build → sign
  sequence. The v0.5.0 CHANGELOG claimed `fire()`
  (callback.go) and `signCallback()` (server_dispatch.go)
  shared a signing core, but the three lines were duplicated
  across both call sites. Both now route through the
  consolidated helper; `resolveFireKey` (which returned
  `*rsa.PrivateKey`) is replaced by `resolveFireKeyPEM`
  (returns `[]byte`) so both paths feed the same shape.

### Tests

- `atomefin/mock/server_v06_test.go`:
  - `TestServer_Idempotency_EncryptedPOST_DecryptsAndExtractsRequestID`
    — drives two `SubmitInformation` calls with the same
    `requestId` through hybrid encryption; second call replays
    from cache (scenario invoked once).
  - `TestServer_Idempotency_EncryptedPOST_BypassesWithoutDecryptKey`
    — pins the v0.5.0 fallback when no decrypt key is wired.
  - `TestServer_AutoCallback_PanicIsolation` — partner-side
    handler panics during `ServeHTTP`; the SDK call still
    completes cleanly; the panic is recorded via `tb.Errorf`.
  - `TestWithAtomeCerts_WiresAllFourOptions` +
    `TestWithAtomeCerts_PartialSetup` — pin the convenience
    option's expansion + partial-setup behaviour.

## [0.5.2] — 2026-05-07

Patch release applying the architect's PROJECT_REVIEW
recommendations. No public-behaviour change; ergonomic +
infrastructure tightening.

### Fixed

- **`MultiValueQueryError` now carries a canonical `// Deprecated:`
  marker** (`atomefin/sign/canonical.go`). The previous
  `**DEPRECATED v0.5.1.**` bold-Markdown form was visible to
  human readers but not to staticcheck / IDE tooling. The
  current marker triggers the
  [SA1019 `using a deprecated function/variable/...`](https://staticcheck.dev/docs/checks/#SA1019)
  diagnostic in partners' editors.
- **Auto-callback signing now uses the inbound `r.Context()`**
  instead of `context.Background()` (`atomefin/mock/server_dispatch.go`).
  Two sites — `signCallback` and `signResponseBody` — leaked
  ctx propagation: a cancelled / deadlined inbound request kept
  its sign call running on a fresh background context. Threaded
  via `fireAutoCallback(ctx, ...)` → `fireCallbackInProcess(ctx, ...)`
  / `fireCallbackToURL(ctx, ...)`. `fireCallbackToURL` also now
  uses `http.NewRequestWithContext` so the network-side
  callback POST honours cancellation.

### Added

- **`SECURITY.md`** at repo root — partner-facing security policy
  with sections covering vulnerability reporting, supported
  versions, the cryptographic surface (signing / hybrid
  encryption / callbacks / mock test keypairs), the
  ECB-by-mandate call-out (with the "do NOT 'fix' to a stronger
  mode without a partner-protocol change" warning), and the
  out-of-scope list.
- **`.github/workflows/spec-drift.yml`** — Monday 08:00 UTC
  sentinel running `make test-spec-drift`. Fires even when no
  PR / push happened; catches upstream `swagger.yaml` drift
  before partners hit it. Manual trigger via
  `workflow_dispatch`.
- **`.github/workflows/fuzz-nightly.yml`** — daily 04:00 UTC
  sweep running `go test -fuzz=. -fuzztime=30s` across each
  package that has Fuzz* targets. Currently covers
  `atomefin/sign/FuzzCanonicalQuery`; future Fuzz targets are
  picked up automatically.
- **`atomefin/mock/idempotency_race_test.go`** — concurrent
  Get / Put / Reset stress test on the v0.5 LRU idempotency
  cache (8 writers × 8 readers × 200 entries × 50 iterations
  + intermittent Resets). Run with `go test -race
  ./atomefin/mock/`. Also includes a single-threaded
  `TestIdempotencyCache_EvictionUnderPressure` pin.

## [0.5.1] — 2026-05-07

Patch release correcting v0.2.3's overzealous multi-value
hard-fail. Per partner clarification, the upstream gateway's
verification semantics are spec-aligned but **asymmetric**: the
wire query keeps every value (no data loss); the verification
canonical observes only the first value per key. v0.2.3
hardened a developer-advisory "callers SHOULD pre-flatten" into
a "callers MUST pre-flatten" — wrong, since partners may
genuinely need to send multi-value parameters and the SDK
should sign the first-value canonical without dropping wire
data.

### Fixed

- **`Client.DoSignedGET` now signs the first-value canonical
  and transmits every wire value.** Single-value calls (the
  99% case) are byte-identical to v0.2.3 — `R13a` (wire ≡
  canonical) is preserved automatically. Multi-value calls
  satisfy the new `R13b` invariant: wire keeps `?tag=a&tag=b`
  shape; canonical signs `?tag=a`. The upstream gateway
  reconstructs the same first-value canonical for verification.
- New test `TestDoSignedGET_R13b_MultiValueWireFullCanonicalFirst`
  pins the asymmetric invariant: server-side reconstruction
  via `sign.CanonicalQueryFirstValue(r.URL.Query())` verifies
  the signature; wire `RawQuery` carries every supplied value.

### Added

- **`sign.CanonicalQueryFirstValue(values url.Values) string`** —
  spec-aligned canonical helper. No error return; multi-value
  inputs emit only the first value per key. Single-value
  inputs produce bytes byte-identical to `CanonicalQuery`'s
  output (when the latter doesn't error). Use this for
  sign-time canonical.
- **`sign.EncodeWireQueryRFC3986(values url.Values) string`** —
  multi-value-preserving wire encoder using the same RFC 3986
  percent-encoding as the canonical helpers. Used by
  `Client.DoSignedGET` to construct the wire bytes; partners
  building their own wire-equivalence harnesses can call it
  directly.

### Deprecated

- **`sign.MultiValueQueryError`** is preserved for backward
  compatibility but should no longer be returned in normal
  flows: the only in-repo caller (`Client.DoSignedGET`) now
  uses `CanonicalQueryFirstValue`. `sign.CanonicalQuery` itself
  retains its v0.2.3 strict behaviour for partners that
  programmatically caught the error to do their own
  pre-flatten — those code paths still compile and behave
  identically.

### Migration

```go
// Today (v0.2.3 — v0.5.0): multi-value queries hard-fail.
_, err := c.DoSignedGET(ctx, "/path", url.Values{
    "tag": []string{"a", "b"}, // → *ValidationError wrapping *MultiValueQueryError
})

// v0.5.1+: multi-value works as expected.
_, err := c.DoSignedGET(ctx, "/path", url.Values{
    "tag": []string{"a", "b"}, // wire: ?tag=a&tag=b ; canonical: ?tag=a
})
// err is nil if the upstream accepts the request.
```

Partners who programmatically caught `*sign.MultiValueQueryError`
to apply a manual pre-flatten can DROP that branch — the SDK
now does the right thing automatically. The error type stays
exported (and `sign.CanonicalQuery` still returns it) so the
catch site compiles unchanged; it just won't fire in normal
flows.

### Changed

- **`docs/MOCK_MODE.md`** — caveat updated: multi-value queries
  are now first-class on `DoSignedGET`. Partners testing custom
  multi-value paths can do so without pre-flattening.
- **`README.md`** — Behavioural Contract section's outbound
  flow updated to mention the asymmetric semantic for GET.

## [0.5.0] — 2026-05-07

Realistic mock-sandbox extension on top of the v0.4 baseline.
Promotes the strict-mode spec server from `qa/specserver/` to
the partner-facing surface and layers idempotency replay +
auto-callback firing on top. **Every v0.4 test continues to
pass unchanged** — every v0.5 extension is opt-in.

### Added

- **`atomefin/mock` ServerOptions** (all default-off):
  - **`WithSpecValidation()`** — pre-validates inbound requests
    against the pinned upstream swagger.yaml (header / query /
    body presence). Rejects with 400 PARAMS_MISSING the same
    way the upstream gateway does. Encrypted POSTs skip body
    validation (the Server has no decryption key).
  - **`WithIdempotency()`** + **`WithIdempotencyCacheSize(n)`** —
    bounded LRU replay cache keyed on
    `(method, path, requestId)`. Default cap 1024. Replays
    carry an `X-Mock-Replay: 1` header. POST: parses body for
    `requestId`. GET: reads from query. Encrypted POSTs bypass
    the cache (v0.5 limitation; v0.6 can wire decrypt-then-cache).
    `Server.Reset()` clears the cache.
  - **`WithAutoCallback(map[string]http.Handler)`** — fires the
    matching `*Event` to a partner-side callback handler after
    the synchronous response is written. In-process via
    `httptest.NewRecorder`. Shares the v0.4 `Fire*Callback`
    signing core via a private `signCallback()` helper.
  - **`WithCallbackURL(url)`** — network sibling of
    `WithAutoCallback`; POSTs the signed callback to a real URL
    (useful when the partner's callback handler runs in a
    separate dev process).
  - **`WithCallbackDelay(d)`** — synthetic delay between sync
    response and auto-callback fire. Default 0 (synchronous).
  - **`WithAutoCallbackKey(privPEM)`** — partner-supplied
    signing key for auto-callback firing. Defaults to the
    bundled mock signing key.
  - **`WithResponseSigning(privPEM)`** — signs response bodies
    and emits the signature in `Authorization`. Forward-compat
    plumbing per Q5 (does Atome sign responses? — partner-
    pending); the SDK doesn't verify yet.

- **21 typed scenario builders** in `atomefin/mock/scenarios_typed.go` —
  pre-shaped Success / Processing / Failed scenarios per endpoint
  family that carry both the sync response AND the matching
  callback event:
  - `AuthSuccess(orderID)` / `AuthProcessing()` / `AuthFailed(code)`
  - `CaptureSuccess(orderID)` / `CaptureProcessing()` / `CaptureFailed(code)`
  - `VoidAuthSuccess()` / `VoidAuthFailed(code)` (no callback per spec)
  - `RefundSuccess(refundID)` / `RefundProcessing()` / `RefundFailed(code)`
  - `RepaymentSuccess(repayID)` / `RepaymentProcessing()` / `RepaymentFailed(code)`
  - `CreditApplicationSuccess()` / `CreditApplicationProcessing()` / `CreditApplicationFailed()`
  - `CreditInformationSuccess()` / `CreditInformationProcessing()` / `CreditInformationFailed()`
  Replace hand-rolled JSON literals at partner test sites.

- **Multi-step scripted lifecycle through composition** —
  `mock.PerEndpoint(map[string]Scenario{...})` is now a struct
  that implements both `Scenario` and the unexported
  `autoCallbackCarrier` capability. When a typed scenario sits
  behind a `POST /auth` key, the server's auto-callback logic
  delegates to the typed scenario's pre-baked `*Event` — no
  new DSL, the "script" is just `PerEndpoint` + `WithAutoCallback`.

- **`examples/mock_demo/realistic_test.go`** — full lifecycle
  walkthrough covering `WithSpecValidation` + `WithIdempotency`
  + `WithAutoCallback` driving auth → capture with auto-fired
  callbacks at each step. Runs on every `go test`.

- **`internal/spec/`** — hidden module-internal home for the
  spec parser / walker / dispatcher previously living at
  `qa/specserver/`. Both `qa/specserver` (CI driver) and
  `atomefin/mock.WithSpecValidation` import it. The pinned
  `testdata/swagger-2026-05-06-7025b2d2.yaml` moved here too —
  single source of truth.
  - **Note:** the architect's design specified
    `atomefin/mock/internal/spec/`; promoted to module-level
    `internal/spec/` because Go's `internal/` visibility rule
    blocks `qa/specserver` (a sibling of `atomefin/`) from
    importing `atomefin/mock/internal/...`. Module-level
    internal preserves the hidden-from-partners property
    while letting both subtrees reach it.
  - Two helpers exported for the new public consumers:
    `spec.OpKey(method, path) string`, `spec.ValidateBody(body, required) (string, error)`.

### Changed

- **`qa/specserver/server.go`** rewritten (~30 lines smaller)
  to import `internal/spec` and re-export `Spec` / `Operation`
  / `LoadDefault` / `PinnedPath` as type-aliases / one-line
  shims. **Zero changes** to the 5 `*_spec_test.go` consumer
  files in `atomefin/payment` / `refund` / `repayment` /
  `bill` / `transaction` / `credit` / `heartbeat_spec_test.go`.
- **`docs/MOCK_MODE.md`** — Roadmap row marks v0.5 as released
  with link to `realistic_test.go`. New "Realistic sandbox"
  section covering all four flags + typed builders + the
  multi-step composition pattern.
- **`README.md`** — package-map row for `atomefin/mock`
  expanded to mention v0.5 flags + typed builders.

## [0.4.0] — 2026-05-07

First-class mock-testing surface for partners. The v0.3.1
RoundTripper / httptest patterns continue to work unchanged;
`atomefin/mock` is opt-in.

### Added

- **`atomefin/mock/`** — new sub-package, stdlib + atomefin-only:
  - **`mock.NewClient(t, opts...)`** returns an
    `*atomefin.Client` wired to an in-process RoundTripper.
    EnvProd is hard-blocked (`t.Fatalf` with a clear message).
    Default base URL is `https://mock.atome-fin.test` (no path
    prefix) so `PerEndpoint` keys are clean `"POST /auth"`.
    Default scenario is `AlwaysSuccess`.
  - **`mock.NewServer(t, scenario)`** returns a
    started `httptest.NewServer` backed by the same Scenario
    dispatch logic. For tests that aren't using
    `*atomefin.Client` directly.
  - **`Scenario` interface** + 5 pre-built builders:
    `AlwaysSuccess()`, `AlwaysProcessing()`,
    `AlwaysFailed(failureCode)`,
    `AlwaysAPIError(httpStatus, code, msg)`,
    `PerEndpoint(map[string]Scenario, fallback)`. Plus a public
    `JSONResponse(status, v any)` helper for partners building
    custom Scenarios.
  - **`Transport`** RoundTripper records `Hits(op)` /
    `Requests()` for after-the-fact assertion (retry counts,
    body shape). `SetScenario` swaps mid-test (e.g. PROCESSING
    → SUCCESS for poll loops).
  - **Seven `Fire*Callback` helpers** —
    `FireAuthCallback`, `FireCaptureCallback`,
    `FireRefundCallback`, `FireRepaymentCallback`,
    `FireAccountChangeCallback`,
    `FireCreditApplicationCallback`,
    `FireCreditInformationCallback`. Each builds a signed
    callback body and dispatches it to a partner's `http.Handler`
    via `ServeHTTP`. Four `FireOption`s configure key source,
    user-fn invocation-count assertion, and response-check skip.
  - **Bundled test keypairs** —
    `MockSigningPrivKeyPEM` / `MockSigningPubCertPEM` /
    `MockEncryptPrivKeyPEM` / `MockEncryptPubCertPEM` (PEM bytes
    committed under `testdata/`). **OFF by default**; opt-in via
    `WithMockKeysAllowed()` (Client) and `WithFireMockKey()`
    (callback). Without an explicit opt-in or a partner-supplied
    key, the helpers fail loud rather than silently share.

- **`examples/mock_demo/demo_test.go`** — partner-flow
  walkthrough that drives `/auth` → SUCCESS, `/capture` →
  PROCESSING, fires a callback at a partner-side handler.
  Runs on every `go test`.

### Changed

- **`README.md`** — package-map row added for `atomefin/mock`.
- `docs/MOCK_MODE.md` Roadmap row for v0.4 marked as released
  (the v0.3.1 patterns continue to work unchanged).

### Production safety

`mock.NewClient` REFUSES `WithEnvironment(EnvProd)` — calling
`t.Fatalf` with a message that names both `EnvProd` and
`REFUSED`. Pinned by `TestNewClient_RefusesEnvProd`. Nothing in
`atomefin/mock` should ever co-exist with a production
configuration accidentally; this guard makes the failure mode
loud and local at test setup.

## [0.3.1] — 2026-05-07

Doc-only release. No public API change; semver-neutral. Pin so
partners testing against `atomefin/...` get a stable label for
the v0.3 mock-mode story.

### Added

- **`docs/MOCK_MODE.md`** — partner-facing guide for testing
  partner code against the SDK without dialling atome-fin. Two
  worked patterns (RoundTripper-based via `WithHTTPClient`;
  socket-based via `httptest.NewServer`), each ~10 lines of
  scaffolding. Caveats section covers the four corners that bite:
  - signing always runs (need a real `WithPrivateKeyPEM` test key,
    even against a mock — generate one once with
    `rsa.GenerateKey(rand.Reader, 2048)`),
  - hybrid-encryption endpoints (`/credit-information`,
    `/credit-application`) require `WithEncryptAtomePublicCertPEM`
    or you get `*ValidationError` BEFORE the RoundTripper fires,
  - callback handlers sit behind partner-owned HTTP frameworks
    (the SDK ships outbound only),
  - request-ID auto-mint is stable across SDK retries (count by
    RoundTripper invocations, not by `RequestID` uniqueness).
- **`docs/mock_mode_examples_test.go`** — both MOCK_MODE.md
  snippets extracted as `Test*` functions and run on every
  `make test`. Compile + execution drift between the doc and
  the live SDK surface is caught at the test gate. Includes a
  compile-only assertion that `WithHTTPClient` remains a stable
  public option.

### Changed

- **`README.md`** — new "Testing your own code against the SDK"
  sub-section under `## Testing` linking to MOCK_MODE.md.

### Coming next

A first-class `atomefin/mock` sub-package is on the v0.4
roadmap: pre-built scenarios (`AlwaysSuccess` /
`AlwaysProcessing` / `AlwaysFailed(code)` / `PerEndpoint(map)`),
seven callback-sender helpers (`FireAuthCallback` etc.),
bundled test keypairs gated behind `WithMockKeysAllowed()`, and
a hard EnvProd-refusal guard so a mock client cannot
accidentally point at production. v0.5 layers a fluent scenario
DSL plus auto-callback firing on top of the v0.4 base. The
v0.3.1 patterns above will continue to work unchanged after
v0.4 / v0.5 ship — opting into `atomefin/mock` is partner-led,
not forced.

## [0.3.0] — 2026-05-07

Adds AES-ECB-PKCS5 + RSA-PKCS#1 v1.5 hybrid encryption for
`/credit-information` and `/credit-application` POSTs (Q31 — Q34
RESOLVED 2026-05-06). Reverts the v0.2.2 stub `*ValidationError`
on those two methods — they now actually work, given the new
encrypt cert option. Every other v0.2 endpoint is unchanged.

### Added

- **`atomefin/encrypt/`** — new sub-package, stdlib-only:
  - `EncryptBody` / `DecryptBody` — AES-ECB-PKCS5 against a
    32-byte key. ECB block walker is partner-protocol-mandated;
    the SDK does not choose it. `crypto/cipher` deliberately
    omits ECB, so `aes.go` walks the block cipher manually via
    `aes.NewCipher`'s `Encrypt` / `Decrypt`.
  - `WrapAESKey` / `UnwrapAESKey` — RSA-PKCS#1 v1.5 (NOT OAEP).
    `MinKeyBits = 2048` enforced.
  - `BuildEncryptHeader` / `ParseEncryptHeader` —
    `Encrypt: symmetricKey=<urlEncoded(base64(...))>`. Parser
    returns `map[string]string` for forward-compat (e.g. an
    `iv=` field if the spec ever moves to CBC).
  - `RandomAESKey` — 32-char A — Z key, **rejection-sampled**
    (cutoff = 234) — fixes the modulo bias the partner sample at
    `~/Downloads/main.go` line 367-370 carries. Statistical
    uniformity test in `key_test.go` over 100k keys / 3.2M chars
    asserts each letter falls within ±1% of 1/26.
  - `Marshal` / `Unmarshal` — high-level envelope; what
    `Client.DoEncryptedSigned` reaches for.
  - External vector test (`external_vector_test.go`,
    hermetic): pre-computed AES ciphertext + key + plaintext +
    encrypt key pair committed under `testdata/`. Pins the AES
    output byte-for-byte; round-trip the RSA wrap (non-
    deterministic). NO `os/exec`.

- **`Client.DoEncryptedSigned(ctx, method, path, plainBody, opts...)`** —
  sibling of `DoSigned`. Hybrid-encrypts the body via
  `encrypt.Marshal`, injects the `Encrypt:` header through
  `WithRequestHeader` (works because `Encrypt` is NOT in the
  reserved-header allowlist), signs the encrypted body bytes,
  and dispatches via the shared `signAndDispatch` retry loop.
  Per-retry the SDK sends the same encrypted body + same
  signature (idempotency keyed on the partner-supplied
  `requestId` inside the plaintext).

- **Two new options** (`atomefin/options.go`):
  - `WithEncryptAtomePublicCertPEM(pem []byte)` — Atome's
    encrypt public key, used to wrap per-request AES keys.
    Required for `/credit-information` and `/credit-application`.
  - `WithEncryptPrivateKeyPEM(pem []byte, password ...[]byte)` —
    partner's encrypt private key, used to unwrap inbound
    encrypted bodies. Q31 RESOLVED 2026-05-06: credit callbacks
    are plaintext today, so v0.3 has no inbound caller — shipped
    for symmetry + forward-compat.
  - Both reuse `sign.LoadPublicCertPEM` / `sign.LoadPrivateKeyPEM`
    (PKCS#1 / PKCS#8 / PKIX / X.509 CERTIFICATE blocks). 2048-bit
    floor enforced.

- **`Client.EncryptAtomePublicKey()` / `Client.EncryptPrivateKey()`** —
  accessors for partners that need to call `encrypt.Marshal` /
  `encrypt.Unmarshal` directly (e.g. custom callback decryption
  tooling).

- **`qa/specserver` v0.3 extension** — walker now collects
  required header parameters from the spec; dispatcher checks
  header presence on every request. When an `Encrypt` header is
  required AND present, body validation is bypassed because the
  spec server has no decryption key. The Authorization header is
  filtered out (signature validation is the sign package's job,
  not the spec server's). `qa/specserver/runner.go`'s `MustClient`
  now ships an encrypt keypair so credit-flow cases run cleanly.

### Changed

- **`credit.SubmitInformation` / `credit.SubmitApplication`** —
  reverts the v0.2.2 `*ValidationError` stubs. Both methods now
  marshal the request, route through `Client.DoEncryptedSigned`,
  and decode the plaintext response normally. The validators
  (`validateCreditInformation`, `validateCreditApplication`) are
  re-wired into the call path — `validation_internal_test.go`
  continues to exercise them white-box.
- **Test rewires** — `TestSubmitInformation_BlockedUntilV0_3` /
  `TestSubmitApplication_BlockedUntilV0_3` removed; replaced by
  `TestSubmitInformation_RejectsMissingEncryptOption` /
  `TestSubmitApplication_RejectsMissingEncryptOption` that pin
  the new precondition guard (no encrypt key → typed
  `*ValidationError`, no network).
- **`qa/specserver/coverage_test.go`** — `outboundCovered`
  re-adds `POST /credit-information` and `POST /credit-application`.
  `TestSpec_AllOutboundEndpointsCovered` no longer skip-warns
  them.
- **New end-to-end test** —
  `atomefin/credit/encrypted_e2e_test.go` drives a decrypting
  httptest server end-to-end through `SubmitInformation` and
  `SubmitApplication`: the server unwraps the AES key, decrypts
  the body, decodes the plaintext into the spec-defined struct,
  and asserts the SDK sent the right shape.

### Migration

```go
// before (v0.2.2 / v0.2.3 — guaranteed *ValidationError)
c, _ := atomefin.New(
    atomefin.WithBaseURL(...),
    atomefin.WithPrivateKeyPEM(signPriv),
)
_, err := credit.New(c).SubmitInformation(ctx, req)
// err = *ValidationError "requires AES+RSA hybrid encryption — lands in v0.3"

// after (v0.3.0 — works on the wire)
c, _ := atomefin.New(
    atomefin.WithBaseURL(...),
    atomefin.WithPrivateKeyPEM(signPriv),
    atomefin.WithAtomePublicCertPEM(atomeSignPub),
    atomefin.WithEncryptAtomePublicCertPEM(atomeEncryptPub), // NEW
)
resp, err := credit.New(c).SubmitInformation(ctx, req)
// err = nil; resp.Data.JumpURL is the KYC web flow.
```

Partners that had the v0.2.2 / v0.2.3 stubs flowing through their
error-handling tree must now treat `*ValidationError` from these
methods as a configuration bug (missing
`WithEncryptAtomePublicCertPEM`) rather than a "this method is
blocked" signal.

## [0.2.3] — 2026-05-06

Patch release closing the v0.1 → v0.2 spec-drift gaps surfaced by
v0.2.2's `qa/specserver/` framework: 5 endpoints undergo
breaking-but-pre-1.0 field renames or signature additions to match
the 2026-05-06 spec snapshot. Plus one signing-canonical fix for a
latent multi-value foot-gun.

v0.2.0 — v0.2.2 partners: every change below is public-API
breaking. Migration code samples follow each entry.

### Fixed

- **`/refund` field renames.** `RefundParam.AuthOrderID` →
  `RefundParam.CaptureRequestID` (semantics also shift: was the
  authOrderId returned by /auth, now the requestId of the prior
  /capture call). `RefundParam.SubOrderRefunds` →
  `RefundParam.SubOrders`. Per-line
  `SubOrderRefundRequest.RefundAmount` → `SubOrderRefundRequest.Amount`.
  Wire JSON keys move from `authOrderId` / `subOrderRefunds` /
  `subOrderRefunds[].refundAmount` to `captureRequestId` /
  `subOrders` / `subOrders[].amount`. Validators update in lockstep;
  Q25 sum-rule preserved.

  Migration:
  ```go
  // before (v0.2.0 — broken on the wire)
  refund.New(c).Refund(ctx, &refund.RefundParam{
      RequestID:            "r-1",
      ExternalReferenceUID: "u-1",
      AuthOrderID:          authOrderID,
      RefundAmount:         500000,
      SubOrderRefunds: []refund.SubOrderRefundRequest{
          {SubOrderID: "so-1", RefundAmount: 500000},
      },
  })

  // after (v0.2.3)
  refund.New(c).Refund(ctx, &refund.RefundParam{
      RequestID:            "r-1",
      ExternalReferenceUID: "u-1",
      CaptureRequestID:     captureRequestID, // was authOrderID
      RefundAmount:         500000,
      SubOrders: []refund.SubOrderRefundRequest{
          {SubOrderID: "so-1", Amount: 500000}, // was RefundAmount
      },
  })
  ```

- **`/bills` field renames.** `BillsParams.StartDate` /
  `BillsParams.EndDate` → `BillsParams.StartMonth` /
  `BillsParams.EndMonth`. Wire JSON / query keys: `startDate` /
  `endDate` → `startMonth` / `endMonth`. Value format also shifts
  from `yyyy-MM-dd` to `yyyyMM` (per spec).

  Migration:
  ```go
  // before
  bill.New(c).Bills(ctx, &bill.BillsParams{
      ExternalReferenceUID: "u-1",
      StartDate:            "2026-04-01",
      EndDate:              "2026-05-31",
  })

  // after (v0.2.3)
  bill.New(c).Bills(ctx, &bill.BillsParams{
      ExternalReferenceUID: "u-1",
      StartMonth:           "202604",
      EndMonth:             "202605",
  })
  ```

- **`/billDetail` signature change — adds required
  `externalReferenceUid`.** `Service.BillDetail(ctx, billID)` →
  `Service.BillDetail(ctx, billID, externalReferenceUID)`. Both
  query params are spec-required.

  Migration:
  ```go
  // before
  bill.New(c).BillDetail(ctx, "202605")

  // after (v0.2.3)
  bill.New(c).BillDetail(ctx, "202605", externalReferenceUID)
  ```

- **`/transactions` field rename + value-format shift.**
  `TransactionsParams.TradeType` → `TransactionsParams.TransactionType`
  with the underlying enum type `TradeType` renamed to
  `TransactionType` and the constant set replaced (was AUTH /
  CAPTURE / VOID / REFUND; now PAYMENT / REFUND / REPAYMENT per
  spec). Wire query keys: `tradeType` → `transactionType`. The
  spec also declares `startDate` / `endDate` in `yyyyMMdd` format
  (no dashes). Response shape's `Transaction.TradeType` field
  also renamed to `Transaction.TransactionType`.

  Migration:
  ```go
  // before
  tx.New(c).Transactions(ctx, &transaction.TransactionsParams{
      ExternalReferenceUID: "u-1",
      TradeType:            transaction.TradeTypeAuth,
      StartDate:            "2026-04-01",
      EndDate:              "2026-05-01",
  })

  // after (v0.2.3)
  tx.New(c).Transactions(ctx, &transaction.TransactionsParams{
      ExternalReferenceUID: "u-1",
      TransactionType:      transaction.TransactionTypePayment,
      StartDate:            "20260401",
      EndDate:              "20260501",
  })
  ```

- **`/transactionDetail` signature change — replaces `tradeID`
  with required `requestID` + `externalReferenceUID` +
  `transactionType`.** `Service.TransactionDetail(ctx, tradeID)` →
  `Service.TransactionDetail(ctx, requestID, externalReferenceUID, transactionType)`.
  The 2026-05-06 spec eliminates `tradeId` entirely; the lookup is
  now keyed by the original payment / refund / repayment requestId
  plus its discriminator.

  Migration:
  ```go
  // before
  tx.New(c).TransactionDetail(ctx, tradeID)

  // after (v0.2.3)
  tx.New(c).TransactionDetail(ctx, originatingRequestID, externalReferenceUID,
      transaction.TransactionTypePayment) // or Refund / Repayment
  ```

- **`sign.CanonicalQuery` returns `(string, error)`; multi-value
  queries hard-fail with `*sign.MultiValueQueryError`.** The
  upstream gateway only retains the first value for repeated keys;
  emitting all values silently produced an asymmetric canonical
  that failed verification with a generic `INVALID_SIGNATURE`. The
  v0.2.3 contract makes the rule explicit: callers must
  pre-flatten multi-value queries before signing. `Client.DoSignedGET`
  surfaces the failure as `*atomefin.ValidationError`. Architect's
  recommendation in
  `docs/internal/SIGN_VERIFY_ENCRYPT_REVIEW.md`; only in-repo
  caller of `sign.CanonicalQuery` is `Client.DoSignedGET`, updated
  atomically.

  Migration (only affects partners that called `sign.CanonicalQuery`
  directly):
  ```go
  // before
  canonical := sign.CanonicalQuery(values)

  // after (v0.2.3)
  canonical, err := sign.CanonicalQuery(values)
  if err != nil {
      // multi-value input — pre-flatten before signing
  }
  ```

### Changed — `qa/specserver/` `SkipRequired:` cleanup

Each closed gap drops the matching `Case.SkipRequired` entry from
the per-package `*_spec_test.go`:

- `atomefin/refund/spec_test.go` — removed 4 entries
  (`captureRequestId`, `subOrders`, `subOrders[].subOrderId`,
  `subOrders[].amount`).
- `atomefin/bill/spec_test.go` — removed 3 entries (`startMonth`,
  `endMonth`, `externalReferenceUid` for /billDetail).
- `atomefin/transaction/spec_test.go` — removed 4 entries
  (`transactionType` × 2, `requestId`, `externalReferenceUid`).

The remaining `SkipRequired:` entries are partner-pending fields
on `/payment-precheck` (5) and `/payment-plan` (11). Tracked
toward a future v0.2.x or v0.3 closure once the partner agreement
solidifies the commerce-domain SubOrder shape.

## [0.2.2] — 2026-05-06

Patch release adding the spec-driven test framework (`qa/specserver/`)
that v0.2.0 should have shipped with: every outbound SDK call is now
re-validated against the pinned upstream `swagger.yaml`'s
required-field set on every CI run, so the next §2.1-class regression
fails locally rather than at production first-call. Also pre-emptively
blocks the two credit-flow methods that today require a hybrid-
encryption envelope the SDK does not yet implement.

### Added

- **`qa/specserver/`** — spec-assertion test framework per
  `docs/internal/SPEC_ASSERTION_TEST_DESIGN.md`. Loads a pinned
  `swagger-{date}-{sha-prefix}.yaml`, walks the schema tree to
  extract per-endpoint required-body / required-query sets
  (resolves `$ref` and recurses into array `items` schemas), and
  stands up a strict `httptest.NewServer` wrapper that emits
  `400 PARAMS_MISSING` when the SDK omits a spec-required field.
  `specserver.RunCases(t, []Case{…})` is the per-package entry
  point; `Case.SkipRequired` provides an inline allowlist for
  partner-pending fields the SDK is knowingly not yet emitting.
  Single test-only dep: `gopkg.in/yaml.v3`.
- **Per-package `*_spec_test.go` coverage of all 25 outbound SDK
  endpoints** — exercises every `payment.*`, `refund.*`,
  `repayment.*`, `bill.*`, `transaction.*`, `credit.*` (account-ops
  and the GETs), and `Client.HeartBeat` method against the
  spec-server on each test pass. The seven inbound callback paths
  are out of scope per the framework's outbound-only design.
- **`TestSpec_AllOutboundEndpointsCovered`** — cross-checks
  `outboundCovered` against the pinned spec's path inventory.
  Stale entries (covered claims an endpoint the spec doesn't
  declare) hard-fail; uncovered outbound spec endpoints skip-warn.
- **Drift-detection sentinel** — `TestSpec_PinnedMatchesUpstream`
  in `qa/specserver/drift_test.go` (build-tagged
  `//go:build specnetwork`). Fetches `https://doc.apaylater.net/white-label/G/swagger.yaml`,
  SHA-256s it, and fails if the upstream digest no longer matches
  the SHA prefix in the pinned filename. Allowlist via
  `qa/specserver/spec_drift_allowlist.txt` for in-flight transitions.
  Wired as `make test-spec-drift`; default `make ci` stays
  hermetic (offline).
- **`make test-spec-drift`** — Makefile target invoking the
  network-fetching drift sentinel.

### Changed

- **`credit.SubmitInformation` and `credit.SubmitApplication` are
  blocked in v0.2.x.** Both methods now return a typed
  `*atomefin.ValidationError` ("requires AES+RSA hybrid encryption
  — lands in v0.3") *before* any network attempt. The 2026-05-06
  spec mandates an `Encrypt` header plus an AES-ECB-PKCS5 body
  sealed with an RSA-encrypted session key on these two endpoints;
  v0.2.x does not yet implement that envelope, so unblocked calls
  would have produced a guaranteed `400 INVALID_ENCRYPTION` from
  upstream. Surfacing the failure locally with a clear migration
  message means partners that had v0.2.0 / v0.2.1 wired against
  the network path see the issue in their dev loop, not in
  production. Validators (`validateCreditInformation`,
  `validateCreditApplication`), request structs, and round-trip
  fixtures are preserved verbatim — v0.3 re-enables the path with
  one edit per method. White-box internal tests
  (`validation_internal_test.go`, package `credit`) continue to
  exercise the validators directly.
- **`atomefin/credit/service_test.go`** — drops the four tests
  that proved a network call against the now-blocked methods
  (`TestService_SubmitInformation_Success` /
  `_AutoMintsRequestID` / `_4xxBecomesAPIError`,
  `TestService_SubmitApplication_Success`); replaced by
  `TestSubmitInformation_BlockedUntilV0_3` and
  `TestSubmitApplication_BlockedUntilV0_3` that pin the typed
  `*ValidationError` shape.
  The retry, ctx-cancellation, and reserved-header semantics
  tests now probe via `ModifyApplicationInfo` (same `invokePost`
  pipeline), since the blocked methods can no longer be used as
  wire-touching probes.

### Known gaps surfaced by `qa/specserver/` (queued for v0.2.3)

The new framework picked up a number of v0.1 → v0.2 spec drifts
that v0.2.0 didn't catch. Each is acknowledged inline at the
`*_spec_test.go` call site via `Case.SkipRequired` so CI stays
green; closing each is a v0.2.3 patch:

- **`/refund`** — SDK sends `authOrderId` / `subOrderRefunds` /
  `subOrderRefunds[].refundAmount`; spec wants `captureRequestId`
  / `subOrders` / `subOrders[].amount`.
- **`/bills`** — SDK sends `startDate` / `endDate`; spec wants
  `startMonth` / `endMonth`.
- **`/billDetail`** — SDK signature takes only `billID`; spec
  also requires `externalReferenceUid`.
- **`/transactions`** — SDK sends `tradeType`; spec wants
  `transactionType`.
- **`/transactionDetail`** — SDK signature takes only `tradeID`;
  spec requires `requestId` + `externalReferenceUid` +
  `transactionType`.
- **`/payment-precheck`** — SDK `PaymentPreCheckSubOrder` lacks
  `categoryId` / `categoryOneName` / `merchantId` / `skuId`; spec
  also requires a top-level `event` field.
- **`/payment-plan`** — SDK lacks the
  `extendInfo.ecommerceOrder` tree (11 fields incl.
  `ecommerceSubOrders`, `orderAmount`, `paymentType`) plus the
  same commerce-side SubOrder fields as `/payment-precheck`.

These are real production-side mismatches, not test-framework
artefacts; v0.2.3 will land the rename + missing-arg pass.

## [0.2.1] — 2026-05-06

Patch release fixing two issues caught by the post-tag completeness
review (`docs/internal/COMPLETENESS_REVIEW_V0.2.md`). v0.2.0 partners
should upgrade — the first issue causes guaranteed `400 PARAMS_MISSING`
on every call to four query GET methods.

### Fixed

- **Four query GET methods now take spec-required `externalReferenceUid`
  param.** v0.2.0 shipped `payment.QueryAuth(ctx, requestID)`,
  `payment.QueryCapture(ctx, requestID)`, `payment.QueryVoidAuth(ctx,
  requestID)`, and `refund.QueryRefund(ctx, requestID)` — but the spec
  requires BOTH `requestId` AND `externalReferenceUid` query params on
  each. First production call would have returned `400 PARAMS_MISSING`.
  Signatures are now `(ctx, requestID, externalReferenceUID)` for all
  four; `repayment.QueryRepayment` and `credit.QueryInformationResult`
  already had the correct shape and are unchanged.
- **`credit.PlatformInformation.UserCreditScore` is `*float64`.**
  v0.2.0 declared it as bare `float64` with `,omitempty` — a
  worst-case `0.0` score silently disappeared on the wire. Now matches
  the v0.1 precedent set by `payment.RequestExtendInfo.UserCreditScore`
  (pointer; pointer-nil signals absence; `0.0` round-trips visibly).

### Migration

Both fixes are public-API breaking but pre-1.0. Adapt callers:

```go
// before (v0.2.0 — broken)
resp, err := payment.New(c).QueryAuth(ctx, "req-1")

// after (v0.2.1)
resp, err := payment.New(c).QueryAuth(ctx, "req-1", externalRefUID)
```

```go
// before (v0.2.0 — silent zero loss)
score := 0.0
info.UserCreditScore = score

// after (v0.2.1)
score := 0.0
info.UserCreditScore = &score
```

## [0.2.0] — 2026-05-06

**28 new endpoints across 6 chunks.** v0.2 lights up the rest of the
spec surface: refund, bill, transaction, repayment, credit, plus
pre-checkout helpers, three new callback handlers, and a one-line
liveness probe. Eight sub-packages now mirror the `atomefin/payment`
shape; the umbrella `atomefin.Client` exposes `DoSignedGET` (signed
GET path with R13 wire-≡-canonical guarantee) and `HeartBeat`. Every
`v0.1.x` import path and field surface is preserved verbatim — pure
additions.

CI is green at tag time; openssl-anchored signing vectors continue
to verify R10/R11/R12/R13 invariants across all new types.

### Added — heart-beat liveness probe (v0.2 chunk #9)

- **`Client.HeartBeat(ctx context.Context) error`** — one-call signed
  liveness probe against `GET /heart-beat`. Returns `nil` on 2xx,
  `*atomefin.APIError` on non-2xx (envelope decoded where present),
  `*atomefin.TransportError` on transport failure. Body is read and
  drained but not surfaced — the spec does not define a stable
  response payload, so partners that need response inspection can
  call `Client.DoSignedGET(ctx, "/heart-beat", nil)` directly until
  the spec stabilises.
- Routed through `DoSignedGET` so retry policy, observer hooks, and
  ctx cancellation in backoff sleeps all apply uniformly. The empty
  canonical query (`sign.CanonicalQuery(nil) == ""`) signs cleanly
  and verifies — pinned by an openssl-anchored test.

### Tests

- `atomefin/heartbeat_test.go` — happy path (Method=GET,
  Path=`/heart-beat`, empty RawQuery), 4xx → `*APIError`, 5xx-then-
  200 retry, ctx-cancel-in-sleep, transport-error pass-through,
  nil-Client safety.

### Added — account-change callback handler (v0.2 chunk #8)

- **`atomefin/callback/account_change_handler.go`** —
  `AccountChangeHandler(v *Verifier, fn func(context.Context, *AccountChangeEvent) error)`
  inbound-only handler for `<accountChangeNotifyUrl>`. Same generic
  `handle[T]` core as RefundHandler — Content-Type, nosniff, full
  ack-envelope semantics, multi-cert verifier support.
- **`atomefin/callback/account_change_types.go`** —
  `AccountChangeEvent` (full callback envelope) wrapping
  `AccountChangeData` with `payment.AccountChanges` (the 11-field
  shared shape), event-type discriminator (`balance.adjust` /
  `account.status.change` / etc.), and a Q24-position-scoped
  `currentStatus` validator that accepts `ACCOUNT_CLOSED` (whereas
  `previousStatus` must reject it).
- Reuses `payment.AccountChanges` deliberately — account-change
  callbacks ride the same credit-change wire shape that
  `auth` / `capture` / `voidAuth` / `refund` responses already emit.
  Repayment, by contrast, gets its own `CommerceAccountChanges` —
  see chunk #5 below for the rationale.

### Tests

- `atomefin/callback/account_change_handler_test.go` — happy paths
  for both event types (balance increase, status close), tampered-
  body 401, multi-cert e2e, replay invokes user fn twice (partner-
  owned dedupe contract), 500 on user error / nil-verifier / nil-
  userFn, fixture-decode round-trip.

### Added — pre-checkout endpoints (v0.2 chunk #7)

- **`payment.New(c).PaymentPreCheck(ctx, *PaymentPreCheckRequest)`** —
  POST `/payment-precheck`. Eligibility / risk pre-flight before
  `/auth`; returns `*PaymentPreCheckResponse` with `Eligible` /
  `AvailableCredit` / `DeniedReason`. Auto-mints `RequestID` when
  empty (mirrors `payment.Auth`'s shape); table-driven validator
  rejects empty `externalReferenceUid`, zero `totalAmount`, non-IDR
  currency.
- **`payment.New(c).PaymentPlan(ctx, *PaymentPlanRequest)`** —
  POST `/payment-plan`. Returns the available installment-plan
  options (1/3/6/9/12 tenors per spec) with per-month
  `CommerceInstallmentDetail` breakdowns. `PaymentPlanData.Plans` is
  bare `json:"plans"` (NOT omitempty) — codifies the paginated-list
  pattern from chunks #3 / #4 so a 0-tenor response round-trips as
  `"plans":[]` rather than dropping to `null`. Validator enforces
  sub-order amount sum == `totalAmount`.

### Tests

- `atomefin/payment/precheck_test.go` (8 tests): success, auto-mint
  request-id, 4xx → APIError, validation table (5 rejection cases),
  R10 amount round-trip, R11 fractional rejection, R12 integer-
  literal-only emission.
- `atomefin/payment/plan_test.go` (10 tests): success (asserts
  `Method=POST`, `Path=/payment-plan`, body shape, plan ordering),
  auto-mint, 4xx → APIError, validation table (6 rejection cases
  including sum-mismatch), `GoldenRoundTrip` × 3 fixtures (full,
  empty, response-only), R10 on `totalAmount` / `principal` / `fee`
  / `interest` / `amount`, R11 fractional rejection, R12
  integer-literal-only across 6 amount keys.

### Added — credit lifecycle + account-ops (v0.2 chunk #6)

- **`atomefin/credit`** — new sub-package covering the spec's
  credit-onboarding lifecycle plus the two account-ops endpoints.
  Constructor: `credit.New(c)`. Account-ops live here (rather than
  in a separate `atomefin/account/` package) by domain cohesion —
  modify-application-info and close-account both operate on a
  credit-application identifier and share the same response
  envelope shape.
  - `Service.SubmitInformation(ctx, *CreditInformationParam) (*CreditInformationResponse, error)` —
    POST `/credit-information`. KYC start; returns a `requestId` +
    `jumpUrl` into the Atome KYC web flow.
  - `Service.SubmitApplication(ctx, *CreditApplicationParam) (*CreditApplicationResponse, error)` —
    POST `/credit-application`. Submit the credit application after
    KYC completes.
  - `Service.QueryResult(ctx, externalReferenceUID) (*CreditApplicationResponse, error)` —
    GET `/credit-result?externalReferenceUid=<id>`. Polls
    application terminal state. **Note:** the spec's `INPROGESS`
    literal (sic — missing R) is preserved verbatim on the wire to
    stay byte-compatible.
  - `Service.QueryInformationResult(ctx, externalReferenceUID, requestID) (*CreditInformationCollectResponse, error)` —
    GET `/credit-information-result`. Polls KYC-collection
    terminal state.
  - `Service.BalanceHistory(ctx, *BalanceHistoryParams) (*BalanceHistoryResponse, error)` —
    GET `/query-balance-history`. Paginated balance ledger.
    **Pagination uses `start`/`count` (per spec), NOT
    `pageNumber`/`pageSize`** — the server's pagination dialect
    differs here from bill / transaction. Auto-pagination wrapper
    deferred to a later chunk.
  - `Service.ModifyApplicationInfo(ctx, *CreditApplicationChangeParam) (*ModifyApplicationInfoResponse, error)` —
    POST `/modify-application-info`. Account-ops: edit a submitted
    credit application.
  - `Service.CloseAccount(ctx, *CloseAccountParam) (*CloseAccountResponse, error)` —
    POST `/close-account`. Account-ops: terminate the account.
- **`atomefin/callback/credit_application_handler.go`** — new
  `CreditApplicationHandler` with type alias
  `CreditApplicationEvent = credit.CreditApplicationResponse`
  (full-envelope alias matching `RefundEvent`). Terminal-only.
- **`atomefin/callback/credit_information_handler.go`** — new
  `CreditInformationHandler` with type alias
  `CreditInformationEvent = credit.CreditInformationCollectResponse`.
  Terminal-only.

### Tests

- `atomefin/credit/service_test.go` — happy path per endpoint
  (asserts method, path, body / query shape), 4xx → `*APIError`,
  nil-Client / nil-Service safety, `New(nil) == nil`.
- `atomefin/credit/validation_test.go` — table-driven rejections
  for every method (empty externalReferenceUid, oversize requestId,
  invalid pagination ranges, etc.).
- `atomefin/credit/marshal_audit_test.go` — `GoldenRoundTrip` ×
  fixtures for every wire shape (information request / response,
  application request / response success / processing / failed,
  query-result, information-result, change request, callbacks);
  R10 / R11 / R12 audits across every amount-bearing type.
- `atomefin/callback/credit_application_handler_test.go` /
  `credit_information_handler_test.go` — happy path, tampered-body
  401, multi-cert e2e, replay, 500 on user error, fixture decode.

### Fixtures

- `qa/testdata/credit_information_request.json`
- `qa/testdata/credit_information_response_success.json`
- `qa/testdata/credit_information_result_response.json`
- `qa/testdata/credit_information_result_failed.json`
- `qa/testdata/credit_application_request.json`
- `qa/testdata/credit_application_response_success.json`
- `qa/testdata/credit_application_response_processing.json`
- `qa/testdata/credit_application_response_failed.json`
- `qa/testdata/credit_application_change_request.json`
- `qa/testdata/callback_credit_application_terminal_success.json`
- `qa/testdata/callback_credit_information_terminal_success.json`

### Added — repayment sub-package (v0.2 chunk #5)

- **`atomefin/repayment`** — new sub-package mirroring the
  payment / refund Service shape. Constructor: `repayment.New(c)`.
  - `Service.Repayment(ctx, *RepaymentParam) (*RepaymentResponse, error)` —
    POST `/repayment-request` (signed body via
    `atomefin.MarshalSigning`, HTML-escape OFF). Auto-mints
    `RequestID` when empty.
  - `Service.QueryRepayment(ctx, requestID, externalReferenceUID) (*RepaymentResponse, error)` —
    GET `/repayment-result?requestId=...&externalReferenceUid=...`
    via `Client.DoSignedGET`. Polling alternative to the PROCESSING
    webhook.
  - `Service.RepaymentPollUntilTerminal(ctx, req, opts)` — reuses
    `payment.PollUntilTerminal` so backoff semantics are identical
    across Service families.
  - Types: `RepaymentParam`, `RepaymentResponse`, `RepaymentResult`,
    `RepaymentExtendInfo`, `RepaymentSettlement`, `SubOrderRepayment`,
    `RepaymentEvent` enum, `RepaymentStatus` enum, and —
    deliberately — **`CommerceAccountChanges`**.
- **`atomefin/callback/repayment_handler.go`** — new
  `RepaymentHandler` with type alias
  `RepaymentEvent = repayment.RepaymentResponse`. Terminal-only.

### Credit-change vectors

The spec defines two credit-change wire shapes, modelled as
separate Go types:
- **`payment.AccountChanges`** is the canonical credit-change vector
  for auth / capture / voidAuth / refund responses and the
  account-change callback.
- **`repayment.CommerceAccountChanges`** is the canonical credit-
  change vector for commerce-domain responses (repayment).

Each carries the field set defined by the spec for its respective
endpoint family.

### Tests

- `atomefin/repayment/service_test.go` — happy paths (`Repayment`,
  `QueryRepayment`), auto-mint, 4xx → `*APIError`,
  `RepaymentPollUntilTerminal` PROCESSING → SUCCESS, `New(nil) ==
  nil`, full nil-Service safety on every public method.
- `atomefin/repayment/validation_test.go` — table-driven rejections
  (nil request, oversize requestId, missing externalReferenceUid /
  authOrderId, zero repaymentAmount, sum-mismatch on sub-orders).
- `atomefin/repayment/marshal_audit_test.go` — `GoldenRoundTrip`
  per fixture, R10 on `RepaymentParam.RepaymentAmount` and
  `CommerceAccountChanges` deltas, R11 fractional rejection, R12
  integer-literal-only.
- `atomefin/callback/repayment_handler_test.go` — happy path,
  tampered-body 401, multi-cert e2e, replay invokes user fn twice,
  500 on user error / nil-verifier / nil-userFn, fixture decode.

### Fixtures

- `qa/testdata/repayment_request.json`
- `qa/testdata/repayment_response_success.json`
- `qa/testdata/repayment_response_processing.json`
- `qa/testdata/query_repayment_response.json`
- `qa/testdata/callback_repayment_terminal_success.json`

### Added — transaction sub-package (v0.2 chunk #4)

- **`atomefin/transaction`** — new GET-only sub-package, smaller
  mirror of bill. Constructor: `transaction.New(c)` (no
  `c.Transaction` accessor — preserves tree-shake).
  - `Service.Transactions(ctx, *TransactionsParams) (*TransactionsResponse, error)`
    — GET `/transactions`, paginated. Optional filters:
    `ExternalReferenceUID`, `AuthOrderID`, `TradeType`,
    `StartDate`, `EndDate`. Pass nil for default first page
    (`PageNumber=1`, `PageSize=20`).
  - `Service.TransactionDetail(ctx, tradeID) (*TransactionDetailResponse, error)`
    — GET `/transactionDetail?tradeId=<id>`. Validator rejects
    empty.
  - `Service.TransactionsAll(ctx, *TransactionsParams) ([]Transaction, error)`
    — auto-pagination iterator (mirrors `bill.BillsAll`).
  - Types (selective per architect's chunk-scoping note — only the
    types reachable from these two endpoints): `Transaction`
    (list-row), `TransactionDetail` (embeds Transaction + optional
    `BillID` / `FailureCode` / `Notes`).
  - `TradeType` enum (closed) — `AUTH` / `CAPTURE` / `VOID` /
    `REFUND` — with `IsValid` + `String`. Reuses `atomefin.Status`
    for the lifecycle field (`tradeStatus`).
  - `TransactionsResponse.IsSuccess() bool` /
    `TransactionDetailResponse.IsSuccess() bool` nil-safe helpers.
  - **`TransactionsData.Items` is bare `json:"items"` (NOT
    omitempty)** — codifies the paginated-list pattern from
    chunk #3 (bill): empty pages round-trip as `[]` rather than
    disappearing to `null`.
- Pure GETs reuse `Client.DoSignedGET` from chunk #1; no signed-body
  marshalling, no callback handler, no new openssl vector.

### Tests

- `atomefin/transaction/service_test.go` (13 tests):
  `TestService_Transactions_Success`,
  **`TestService_Transactions_MultiParam_R13_AtScale`** (7-param
  query, server reconstructs canonical, runs verifier, pins
  `r.URL.RawQuery == canonical` byte-equal),
  `TestService_TransactionDetail_Success` +
  `RejectsEmptyTradeID`, `TestService_TransactionsAll_AutoPaginates`,
  `TestService_Transactions_4xxBecomesAPIError`,
  `TestNew_NilClient_ReturnsNil`,
  `TestNilService_AllMethodsReturnError`,
  `TestTransactions_Validate` (3 rejection cases),
  `TestTradeType_IsValid` (4 valid + 4 invalid),
  `TestTradeType_StringIsWireLiteral`,
  `TestTransactions_NilParamsUsesDefaults`.
- `atomefin/transaction/marshal_audit_test.go` (8 tests):
  `GoldenRoundTrip` × 5 fixtures, R10 corpus on
  `Transaction.Amount`, R11 fractional rejection, R12
  integer-literal-only.

### Fixtures

- `qa/testdata/transactions_response.json` (3-row: AUTH+CAPTURE+REFUND)
- `qa/testdata/transactions_response_empty.json` (preserves `items: []`)
- `qa/testdata/transactionDetail_response.json` (CAPTURE with
  `billId` + `notes`)
- `qa/testdata/transactionDetail_response_minimal.json` (bare AUTH)
- `qa/testdata/transactionDetail_response_failed.json` (FAILED +
  `failureCode = RISK_REJECT`)

### Documentation

- `README.md` — two new endpoint table rows for `/transactions`
  and `/transactionDetail`; package map gains
  `atomefin/transaction`.

### Added — bill sub-package (v0.2 chunk #3)

- **`atomefin/bill`** — new GET-only sub-package mirroring the
  payment / refund Service shape. Constructor pattern: `bill.New(c)`
  (no `c.Bill` accessor — preserves tree-shake).
  - `Service.Bills(ctx, *BillsParams) (*BillsResponse, error)` —
    GET `/bills`, paginated. Optional filters via `BillsParams`:
    `ExternalReferenceUID`, `BillID`, `StartDate`, `EndDate`. Pass
    nil for the default first page (`PageNumber=1`, `PageSize=20`).
  - `Service.BillDetail(ctx, billID) (*BillDetailResponse, error)` —
    GET `/billDetail?billId=<yyyyMM>`. Validator rejects empty.
  - `Service.BillsUnpaid(ctx, *BillsUnpaidParams) (*BillsResponse, error)` —
    GET `/billUnpaid`, paginated. Server pre-filters to unpaid
    rows.
  - `Service.BillsAll(ctx, *BillsParams) ([]Bill, error)` —
    convenience auto-pagination iterator that walks every page
    until short-page or `Total` reached. ctx-cancellable between
    pages.
  - Types: `Bill`, `BillDetail` (embeds `Bill` plus `Orders` /
    `Discounts`), `BillOrder`, `BillDiscounts`, `Discount`,
    `DiscountDetail`. Plus `OverdueStatus` enum
    (`ON_TIME` / `GRACE_PERIOD` / `OVERDUE`) with `IsValid` +
    `String` helpers.
  - `BillsResponse.IsSuccess() bool` / `BillDetailResponse.IsSuccess() bool`
    nil-safe convenience helpers.
  - All money fields are `int64` minor units; `Currency` uses the
    named-type from v0.1.1.
  - Default pagination constants: `bill.DefaultPageNumber = 1`,
    `bill.DefaultPageSize = 20`. Validators cap `PageSize <= 1000`
    as a sanity guard (server-side cap may be stricter).
- Pure GETs reuse `Client.DoSignedGET` from chunk #1; no signed-body
  marshalling, no callback handler.

### Tests

- `atomefin/bill/service_test.go` (15 tests):
  `TestService_Bills_Success` (asserts `Method=GET`, `Path=/bills`,
  RawQuery sorted alphabetically),
  **`TestService_Bills_MultiParam_R13_AtScale`** (architect's stress
  case — 6-param query, server reconstructs canonical from
  `r.URL.Query()`, runs verifier, also pins
  `r.URL.RawQuery == canonical` byte-equal),
  `TestService_BillDetail_Success`,
  `TestService_BillDetail_RejectsEmptyBillID`,
  `TestService_BillsUnpaid_Success`,
  `TestService_BillsAll_AutoPaginates` (3 pages × 2 rows + 1 short
  page → terminates correctly),
  `TestService_BillsAll_TerminatesOnEmpty`,
  `TestService_Bills_4xxBecomesAPIError`,
  `TestNew_NilClient_ReturnsNil`,
  `TestNilService_AllMethodsReturnError` (no panic on every public
  method),
  `TestBills_Validate` (3 rejection cases),
  `TestBillsUnpaid_Validate` (3 rejection cases),
  `TestOverdueStatus_IsValid`,
  `TestOverdueStatus_StringIsWireLiteral`,
  `TestBills_NilParamsUsesDefaults`.
- `atomefin/bill/marshal_audit_test.go` (12 tests):
  `GoldenRoundTrip` × 5 fixtures (bills full / empty,
  billDetail full / no-discounts, billsUnpaid); R10 amount corpus
  on `Bill.TotalAmount`, `BillOrder.Amount`, `Discount.Amount`;
  R11 fractional rejection on `Bill.TotalAmount` and
  `Discount.Amount`; R12 integer-literal-only on `Bill` and
  `BillDiscounts`.

### Fixtures

- `qa/testdata/bills_response.json` — 2-row paginated response.
- `qa/testdata/bills_response_empty.json` — empty page (preserves
  `bills: []` shape — `BillsData.Bills` is bare `json:"bills"` so
  empty pages don't drop to `null`).
- `qa/testdata/billDetail_response.json` — full single-bill incl.
  orders + discount summary.
- `qa/testdata/billDetail_response_no_discounts.json` — variant
  without the optional discounts block.
- `qa/testdata/billsUnpaid_response.json` — overdue-bill row.

### Documentation

- `README.md` — three new endpoint table rows for `/bills` /
  `/billDetail` / `/billUnpaid`; package map gains an
  `atomefin/bill` row.

### Added — refund sub-package (v0.2 chunk #2)

- **`atomefin/refund`** — new sub-package mirroring `atomefin/payment`.
  Constructor pattern: `refund.New(c)` (no `c.Refund` accessor — keeps
  the umbrella tree-shake-friendly for partners that only need
  payment).
  - `Service.Refund(ctx, req *RefundParam) (*RefundResponse, error)` —
    POST `/refund` (signed body via `atomefin.MarshalSigning`,
    HTML-escape OFF). Auto-mints `RequestID` via `Client.NewRequestID()`
    when empty; mirrors `payment.Auth`'s shape.
  - `Service.QueryRefund(ctx, requestID string) (*RefundResponse, error)` —
    GET `/query-refund?requestId=<id>` via the new
    `Client.DoSignedGET` (chunk #1). Same envelope as `Refund` —
    polling alternative to the PROCESSING webhook.
  - `Service.RefundPollUntilTerminal(ctx, req, opts)` — reuses
    `payment.PollUntilTerminal` so backoff semantics are identical
    across Service families.
  - Types: `RefundParam`, `RefundResponse` (wraps `RefundResult`),
    `SubOrderRefundRequest`, `SubOrderRefundInfo`. `RefundResult.AccountChanges`
    re-uses `payment.AccountChanges` (no duplication; refund imports
    payment, no cycle).
  - `IsTerminal` / `IsProcessing` helpers on `RefundResponse`,
    nil-safe; mirrors the payment response helpers.
  - `(s *Service).Client()` accessor; nil-safe `checkConfigured`
    guard at the top of every public method (mirrors payment's
    nil-Service safety from v0.1.1).
- **`atomefin/callback/refund_handler.go`** — new `RefundHandler`
  reusing the generic `handle[T]` core. Type alias
  `RefundEvent = refund.RefundResponse` so partners don't learn a
  parallel callback schema.

### Q25 — partial-refund semantics (partner-pending, conservative)

- The 2026-05-06 spec snapshot is silent on whether `refundAmount`
  may be less than the prior `authAmount` (or less than the sum of
  the sub-order refund lines). Validator enforces the strict-equal
  rule
  `refundAmount == Σ subOrderRefunds[].refundAmount` mirroring
  capture's sum-rule. Documented in `atomefin/refund/doc.go` and in
  `atomefin/refund/refund.go`'s `validateRefund`. Partners that
  need partial refunds should construct `subOrderRefunds` covering
  only the lines they want refunded and set `refundAmount` =
  Σ of those lines. The validator can relax in a minor release once
  the spec clarifies.

### Documentation

- `README.md` — three new rows in the Implemented endpoints table
  for `/refund`, `/query-refund`, `<refundNotifyUrl>`. Package map
  gains an `atomefin/refund` entry; the existing `atomefin/payment`
  row updated to list the v0.2 `Query*` additions; the
  `atomefin/callback` row gains `RefundHandler`.

### Tests

- `atomefin/refund/service_test.go` — happy paths
  (`TestService_Refund_Success` asserts `Method=POST`, path=`/refund`,
  body contains the requestId), auto-mint, 4xx → `*APIError`,
  QueryRefund happy path + 4xx, `RefundPollUntilTerminal` PROCESSING
  → SUCCESS, `New(nil) == nil`, full nil-Service safety on every
  public method, table-driven validation with 9 rejection cases
  (nil request, long requestId, missing externalReferenceUid,
  missing authOrderId, zero refundAmount, empty subOrderRefunds,
  empty subOrderId, zero sub-refundAmount, sum-mismatch Q25),
  QueryRefund empty/long requestId rejection.
- `atomefin/refund/marshal_audit_test.go` — `GoldenRoundTrip` per
  fixture × matching type (RefundParam, RefundResponse success /
  processing / failed, query-refund response, callback body); R10
  amount corpus on `RefundParam.RefundAmount` and
  `SubOrderRefundRequest.RefundAmount`; R11 fractional-amount
  rejection on both; R12 integer-literal-only assertion;
  R3 omitempty / R4 required-emit on `RefundParam`.
- `atomefin/callback/refund_handler_test.go` — happy path
  (Content-Type, X-Content-Type-Options=nosniff, ack envelope
  shape), tampered-body 401, multi-cert end-to-end (signed with old
  key, verifier holds both), replay invokes user fn twice (partner-
  owned dedupe contract), 500 on user error, nil-verifier / nil-
  userFn → 500, fixture decode.

### Fixtures

- `qa/testdata/refund_request.json`
- `qa/testdata/refund_response_success.json`
- `qa/testdata/refund_response_processing.json`
- `qa/testdata/refund_response_failed.json`
- `qa/testdata/query_refund_response_success.json`
- `qa/testdata/callback_refund_terminal_success.json`

### Added — DoSignedGET + Query* (v0.2 chunk #1)

- **`Client.DoSignedGET(ctx, path, query, opts...)`** —
  GET-equivalent of `DoSigned`. Signs `sign.CanonicalQuery(query)` and
  assigns the SAME bytes to `req.URL.RawQuery` so the wire is
  byte-equal to the signing canonical (architect §1 R13 invariant —
  prevents `+`-vs-`%20` drift that `url.Values.Encode()` would
  introduce). Same retry/observer/headers/error-envelope/limit-
  reader pipeline as `DoSigned`. ctx cancellation is honoured
  during backoff sleeps. `DoSigned` and `DoSignedGET` now share a
  private `signAndDispatch` helper — no behaviour change to the
  POST path.
- **`payment.New(c).QueryAuth(ctx, requestID)`** /
  **`QueryCapture(ctx, requestID)`** / **`QueryVoidAuth(ctx, requestID)`**
  — typed wrappers around `DoSignedGET` for the spec's polling
  endpoints (`GET /query-auth` / `GET /query-capture` /
  `GET /query-voidAuth`). Each returns the SAME envelope shape as
  the POST counterpart (`*payment.AuthResponse` etc.) so partners
  can switch between webhook-driven and poll-driven completion
  detection without learning a parallel response schema. Validators
  reject empty / >64-char `requestID` before the network round-trip.

### Changed

- `Client.DoSigned`'s `ValidationError` message on non-POST verbs
  updated to point at `DoSignedGET` for the GET path.

### Documentation

- `README.md` — three new rows in the Implemented endpoints table
  for the `/query-*` GET endpoints.
- `DESIGN.md` §5 — GET-path note rewritten: GET is no longer
  reserved-only, `DoSignedGET` is the first-class entry point,
  `payment.QueryX` are the typed wrappers; cross-reference to the
  R13 wire-≡-canonical invariant test.

### Tests

- `atomefin/dosigned_get_test.go` — 9 tests covering R13
  (`TestDoSignedGET_R13_WireEqualsCanonical` — server-side rebuild
  of canonical from `r.URL.Query()` + verifier round-trip),
  4xx → APIError, 5xx retries, retry idempotency (canonical bytes
  identical across attempts), ctx-cancel-in-sleep, reserved-header
  allowlist, custom-header passthrough, bad-path validation,
  nil-client safety, empty-query passthrough.
- `atomefin/payment/query_test.go` — 7 tests: happy path per
  endpoint (asserts Method=GET, Path, RawQuery byte-shape),
  empty-requestID rejection, >64-char requestID rejection,
  nil-Service safety, 4xx-becomes-APIError.

## [0.1.1] — 2026-05-06

Patch release tracking the upstream spec snapshot dated 2026-05-06:
one latent-bug fix, one tightening, and the snapshot stamp updates.
Non-breaking on the wire and on the public API surface (named-type
Currency promotion is the one micro-break — `string(c)` casts are
the only callers affected).

### Fixed

- **`payment.CaptureRequest.ExternalReferenceUID`** is now a required
  field on the request body. v0.1.0 shipped without it, which made
  `/capture` non-compliant against both the v1-draft and the
  2026-05-06 snapshot of the upstream spec. The validator rejects
  empty values before the network round-trip; the QA fixture
  `qa/testdata/capture_request.json` is updated to include the field;
  `examples/auth_capture/main.go` now mirrors the auth request's
  `ExternalReferenceUID` into the capture request, matching the
  expected partner pattern.

### Changed

- **`atomefin.Currency` is now a named type, enum-locked to `IDR`.**
  v0.1.0 shipped `type Currency = string` (transparent alias) and
  flagged Q10 (currency set) as open. The 2026-05-06 spec snapshot
  resolves Q10 to a single supported currency: Indonesian rupiah.
  v0.1.1 promotes the type to `type Currency string` (named) and
  adds:
  - `const CurrencyIDR Currency = "IDR"`
  - `(Currency).IsValid() bool` — strict, returns true only for IDR
  - `(Currency).String() string` — wire-literal passthrough

  Decode policy stays **permissive** (any string accepted on inbound
  for forward-compat with v2 currencies); outbound validators reject
  non-IDR via `IsValid`. Migration: code that used to pass `string`
  values directly to a `Currency` field via raw `string(...)` casts
  now needs an explicit `atomefin.Currency(s)` conversion. String
  literals (`var c atomefin.Currency = "IDR"`) continue to work
  unchanged.

### Documentation

- **Spec snapshot stamp updated** from 2026-04-22 → **2026-05-06**
  in `README.md` (Implemented endpoints section) and `DESIGN.md`
  (§13/Q20 spec-stability note).
- **`DESIGN.md` §13/Q10` annotated **RESOLVED 2026-05-06** with the
  IDR-only resolution and a pointer to the new `Currency` named-type
  + `CurrencyIDR` constant + `IsValid` helper.

### Coming next

v0.2 is currently scoped for the partner-pending Q-set (separate
PSS cert exchange, Q5 timestamp/nonce header, Q9 rate-limit/Retry-
After handling). No timeline yet; behind any of those landing.

## [0.1.0] — 2026-05-05

First feature-complete cut covering the atome-fin white-label "G"
Auth-Capture-Void spec end-to-end.

### Renamed

- **Project rebrand: `apaylater` → `atomefin` → `atome-fin`** (all
  on 2026-05-05). The published brand and module path settle on
  **`atome-fin`** (with hyphen):
  - **Module path**: `github.com/atome-fin/atome-fin-go-sdk`
  - **Go package name**: `atomefin` (NO hyphen — Go syntax forbids
    `-` in package identifiers, so the importable name retains the
    fused form). Partners write
    `import "github.com/atome-fin/atome-fin-go-sdk/atomefin"` and
    call `atomefin.New(...)`. The disambiguation is documented at
    the top of `atomefin/doc.go`.
  - **Environment variables**: `ATOME_FIN_*` (env-var convention is
    underscores, so `ATOME_FIN_PRIV_KEY_PEM` etc., not
    `ATOME-FIN_*`).
  - **Brand prose** in READMEs / DESIGN / docs: `atome-fin`.
  - **LICENSE**: copyright reads "atome-fin-go-sdk contributors".
  - **What does NOT change**: `package atomefin` declarations
    (Go syntax), the `atomefin/` directory (matches the package
    name), `atomefin.X` Go callsites, and the `"atomefin: ..."`
    error-message prefix (idiomatic Go — error strings carry the
    importable package name).
  - **Atome (the counterparty)** is untouched everywhere —
    `Atome`-prefixed identifiers (`WithAtomePublicCertPEM`,
    `SchemeAtomeKeyed`, "Atome public cert") and the spec's external
    URLs (`apaylater.net`, `api.atome.id`) stay verbatim. Atome and
    atome-fin are distinct entities.

### Changed

- **Q7 RESOLVED — partner identity is NOT a wire header.** The spec's
  partner-identification mechanism is the dedicated API URL plus the
  RSA certificate exchange; there is no `X-Partner-Id` /
  `X-Merchant-Id` header on the wire. Removed the provisional header
  emission from `populateHeaders`. `WithPartnerID` / `WithMerchantID`
  stay supported but are now optional log-enrichment hooks only —
  `atomefin.New(...)` no longer requires `WithPartnerID`. Existing
  partners that constructed with the option keep working without a
  code change; the value flows into `Client.PartnerID()` /
  `MerchantID()` accessors for use in log fields.

### Added

- **`atomefin/sign`** — RSA-2048 signing primitives:
  - `Signer` / `Verifier` interfaces with PKCS#1-v1.5 (default) and
    RSA-PSS (`WithSaltedPSS` / `WithVerifierSaltedPSS`) implementations.
  - `LoadPrivateKeyPEM` / `LoadPublicCertPEM` accepting PKCS#1, PKCS#8,
    PKIX, and X.509 CERTIFICATE blocks.
  - `CanonicalQuery` for the GET signing canonical (reserved; no GET
    endpoints in v1).
  - 95.9% test coverage with fuzz tests on the canonical-query path.

- **`atomefin`** — umbrella package:
  - `Client` constructed via `atomefin.New(opts...)` with functional
    options for HTTP client, base URL / environment, signer, Atome
    public key, retry policy, request-id generator, logger, observer,
    body-size cap, custom authorization scheme, and more.
  - `DoSigned(ctx, method, path, body, opts...)` — single signed-transport
    entry point used by `payment.Service`.
  - `WithRequestHeader(key, value)` per-call header injection (used by
    `/auth` for the `sessionid` header). Reserved headers
    (`Authorization`, `Content-Type`, `User-Agent`, `Accept`) cannot be
    overridden.
  - `MarshalSigning(v) ([]byte, error)` — `json.Encoder` with
    `SetEscapeHTML(false)`, trailing-newline-stripped — guarantees the
    bytes signed equal the bytes transmitted.
  - Typed errors: `APIError`, `TransportError`, `SignatureError`,
    `ValidationError`. All implement `Temporary()` and `Unwrap()`.
  - Typed enums: `Status`, `Code`, `FailureCode`, `AccountStatus`.
    Spec-byte-for-byte literals; `IsTerminal` / `IsSuccess` helpers.
  - `Amount = int64` alias and `Currency = string` alias.
  - `Environment` (`EnvTest` / `EnvPre` / `EnvProd`) with the spec's
    placeholder URLs and `BaseURL(env)` accessor.
  - `DefaultRequestID` — 32-char ULID-like hex idempotency-key
    generator (well under the spec's 64-char cap).
  - `Client.Close() error` — no-op stub for v0.1; reserved for v0.2
    background goroutine cleanup.

- **`atomefin/transport`** — exposed plumbing:
  - `RetryPolicy` with jittered exponential backoff (3 attempts,
    250ms × 2^n ± 20%, cap 4s, retries on 5xx + transport-level
    errors only).
  - `Logger` / `NopLogger` interface (slog-compatible shape).
  - `NewSlogLogger(*slog.Logger) Logger` — wraps slog with the SDK's
    PII redactor (`Authorization`, `sessionid`, shipping-* fields,
    `externalReferenceUid`, etc.).
  - `Observer` / `NopObserver` for metrics / tracing. Every Observer
    call site is wrapped in panic-recovery.
  - `BuildUserAgent(version, suffix)` for the default
    `atome-fin-go-sdk/0.1.0 (go1.22; goos/goarch)` header.

- **`atomefin/payment`** — outbound service:
  - `Service` with `Auth` / `Capture` / `VoidAuth` methods plus
    `*PollUntilTerminal` typed wrappers around the generic
    `PollUntilTerminal[T]` helper.
  - `payment.New(*atomefin.Client)` constructor (avoids the
    `client.Payment` import-cycle constraint; documented in
    `payment/doc.go`).
  - Full sub-type tree: `SubOrder`, `RequestExtendInfo`, `DeviceInfo`,
    `GeoPoint`, `DeviceProfile`, `BuildInfo`, `WifiAP`, `IPAddress`,
    `Address`, `ShippingAddress`, `PaymentRiskInfo`, `Platform`,
    `AccountChanges` (11 fields, signed deltas), `InstallmentDetail`,
    `InstallmentPlan`, `SubOrderInstallmentPlans`,
    `AuthExtendInfoResp`, `CaptureExtendInfoResp`, `AgreementRef`.
  - Position-scoped `AccountStatus` validation: `IsValidPreviousStatus`
    rejects `ACCOUNT_CLOSED`; `IsValidCurrentStatus` accepts.
  - `IsValidScore` for the `userCreditScore` 0..1 range.
  - Per-method client-side validation (sub-order sum mismatch,
    `requestId` length, `sessionid` length, etc.).

- **`atomefin/callback`** — inbound receivers:
  - `Verifier` with multi-cert slot (slice of `sign.Verifier`,
    succeeds on any).
  - `NewVerifier`, `FromClient`, `FromCertPEMs` constructors.
  - `AuthHandler` / `CaptureHandler` returning `http.Handler` with
    spec-aligned ack semantics: 200/`SUCCESS`, 401/`INVALID_SIGNATURE`,
    500/`SERVER_ERROR`, 400/`WRONG_PARAMS_FORMAT`, 405 on non-POST.
    Every response sets `Content-Type: application/json; charset=utf-8`
    and `X-Content-Type-Options: nosniff`.
  - `AuthEvent = payment.AuthResponse` and
    `CaptureEvent = payment.CaptureResponse` type aliases — partners
    do not learn a parallel callback schema.
  - 1 MiB default body cap (`WithBodyLimit`).

- **`qa/marshal`** — generic round-trip harness:
  - `GoldenRoundTrip[T]`, `StrictDecode[T]`, `AssertOmitemptyZero[T]`,
    `AssertRequiredEmits[T]`, `AssertAmountRoundtrip[T]`,
    `AssertRejectsFractionalAmount[T]`, `AssertAmountKeysAreInteger[T]`.
  - `AmountCorpus()` covering the full `int64` range plus negatives.

- **`qa/testdata/`** — 24 wire-format fixtures covering every spec
  request, every spec response, every error envelope, and every
  callback shape.

- **`examples/`** — runnable demos:
  - `auth_capture/` — outbound `Client` → `/auth` → `/capture` flow.
  - `webhook_server/` — inbound callback receiver, single-cert and
    multi-cert (rotation overlap) modes.

- **Tooling**:
  - `Makefile` with `build`, `test`, `test-race`, `lint`, `vet`,
    `fmt`, `fmtcheck`, `cover`, `examples`, `sandbox-smoke` (gated
    behind `ATOME_FIN_RUN_SMOKE=1`), `sandbox-webhook`, `clean`.
  - GitHub Actions workflow (`go vet`, `go test -race`, `gofmt`,
    `go build ./examples/...`).
  - `golangci-lint` config.

### Known assumptions (track via `DESIGN.md` §13)

| Q | Assumption | Switch on |
|---|---|---|
| Q1 | Spec-placeholder base URLs | `atomefin.WithBaseURL` |
| Q2 | **PARTIALLY RESOLVED 2026-05-05** — algorithm locked to RSA-2048 / SHA-256 / PKCS#1 v1.5 / base64-standard via openssl vector at `atomefin/sign/testdata/`; wire-format of `Authorization` header value still partner-pending | `atomefin.WithAuthorizationScheme` |
| Q2b | **NEW 2026-05-05** — spec mandates a SEPARATE cert exchange for the salted-PSS variant; today's `sign.WithSaltedPSS` / `WithVerifierSaltedPSS` reuse the default keypair → not spec-compliant for PSS, doc-only gap (PKCS#1 v1.5 default path is unaffected) | v0.2: add `WithSaltedPSSPrivateKeyPEM` / `WithSaltedPSSAtomePublicCertPEM` |
| Q3 | No `keyId` header — cert rotation out-of-band | `callback.NewVerifier` multi-cert |
| Q4 | PKCS#1-v1.5 default; PSS via opt-in (see Q2b for separate-cert gap) | `sign.WithSaltedPSS` |
| Q5 | No timestamp / nonce header | `populateHeaders` extension |
| Q6 | Caller-managed `sessionid` lifecycle | n/a |
| ~~Q7~~ | **RESOLVED 2026-05-05** — partner identity = dedicated API URL + cert exchange; no partner header emitted | n/a |
| Q9 | No 429 / Retry-After handling | extend `RetryPolicy.RetryOnStatus` |
| Q11 | `billDate` / `dueDate` are pass-through strings | parse when TZ confirmed |
| Q22 | `originalAmount` is `int64` despite spec `type: number` | R11 catches drift |

### Coverage at v0.1.0 ship

| Package | Coverage |
|---|---|
| `atomefin/sign` | 95.9% |
| `atomefin/transport` | 92.7% |
| `atomefin/callback` | 88.6% |
| `atomefin` | 87.8% |
| `qa/marshal` | 76.4% |
| `atomefin/payment` | 73.8% |

[Unreleased]: https://github.com/atome-fin/atome-fin-go-sdk/compare/v0.8.10...HEAD
[0.8.10]: https://github.com/atome-fin/atome-fin-go-sdk/compare/v0.8.9...v0.8.10
[0.8.2]: https://github.com/atome-fin/atome-fin-go-sdk/compare/v0.8.1...v0.8.2
[0.8.1]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.8.1
[0.8.0]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.8.0
[0.7.0]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.7.0
[0.6.1]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.6.1
[0.6.0]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.6.0
[0.5.2]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.5.2
[0.5.1]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.5.1
[0.5.0]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.5.0
[0.4.0]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.4.0
[0.3.1]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.3.1
[0.3.0]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.3.0
[0.2.3]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.2.3
[0.2.2]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.2.2
[0.2.1]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.2.1
[0.2.0]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.2.0
[0.1.1]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.1.1
[0.1.0]: https://github.com/atome-fin/atome-fin-go-sdk/releases/tag/v0.1.0
