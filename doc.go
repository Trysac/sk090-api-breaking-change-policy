// Package apibreakingchangepolicy is a small, dependency-free Go library: Classify API contract changes as breaking, risky or safe and define a deprecation and versioning policy. Reads a change list or OpenAPI snippets; outputs a policy and per-change verdicts
//
// The public API is every exported identifier of this root package. Functions are pure: they do
// no I/O, keep no global mutable state and report invalid input through returned errors.
package apibreakingchangepolicy
