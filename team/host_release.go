//go:build !debug

package team

// hostOverrideAllowed is false in release builds: the enrollment host comes from
// an external paretosecurity:// link and must never be trusted.
const hostOverrideAllowed = false
