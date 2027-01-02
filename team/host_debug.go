//go:build debug

package team

// hostOverrideAllowed lets debug builds enroll against another server.
// Build with GOFLAGS=-tags=debug.
const hostOverrideAllowed = true
