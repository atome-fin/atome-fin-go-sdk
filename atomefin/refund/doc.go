// Package refund implements the outbound refund flow plus the
// inbound refund-terminal callback type-aliases used by
// atomefin/callback. v0.2 chunk; the spec exposes three refund
// surfaces:
//
//   - POST /refund          partner → atome-fin (signed body)
//   - GET  /query-refund    partner → atome-fin (signed query;
//     polling alternative to the PROCESSING webhook)
//   - POST <refundNotifyUrl> atome-fin → partner (terminal-state
//     webhook; handler in atomefin/callback)
//
// # Constructor pattern (mirrors payment)
//
// Like payment, refund avoids the import-cycle that a typed
// `client.Refund` field would create. Construct the Service via
// refund.New(c) where c is an *atomefin.Client:
//
//	c, err := atomefin.New(...)
//	rfd := refund.New(c)
//	res, err := rfd.Refund(ctx, &refund.RefundParam{...})
//
// One extra constructor call vs. method-chaining; partners that
// don't need refund don't pay for it (tree-shake-friendly).
//
// # Q25 — partial-amount semantics (closed)
//
// The SDK does not compare `refundAmount` with the sub-order amounts;
// both are transmitted verbatim and the gateway owns the sum rule (and
// any partial-refund policy).
package refund
