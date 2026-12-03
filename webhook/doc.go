// Package webhook verifies and decodes inbound Bridge webhook deliveries;
// webhook endpoint management lives in package webhooks.
//
// The package sends no request and needs no API client or API key. It works
// on the raw bytes an HTTP server received.
//
// Bridge signs every delivery with the endpoint's own RSA key and sends the
// signature in the X-Webhook-Signature header as t=<ms>,v0=<base64>, where t
// is the send time in Unix milliseconds. The signature is RSA PKCS#1 v1.5
// over SHA256(SHA256(t + "." + raw body)), checked against the endpoint's
// public key. Verify the exact raw bytes before any decoding: a body that was
// decoded and re-encoded no longer matches the signature.
//
// A Verifier can hold several public keys, so an endpoint can rotate its key
// without dropping deliveries signed by the old one.
//
// Bridge may deliver the same event more than once and re-stamps t on every
// retry. Deduplicate on the event id, and treat the payload as a hint: re-read
// the object through the API before acting on it.
//
// To serve deliveries, parse each endpoint key with [ParsePublicKey] and build
// a [Verifier] with [NewVerifier], optionally with [WithTolerance] and
// [WithErrorHandler]. Mount [Verifier.Handler] on the webhook route. On other
// routers, cap the body at [MaxBodyBytes] and call [Verifier.ConstructEvent]
// with the [SignatureHeader] value. Decode an event's object with
// [DecodeObject]. Sign test deliveries with package webhooktest.
package webhook
