// Package apibreakingchangepolicy classifies API contract changes as breaking,
// risky or safe and drafts a deprecation and versioning policy.
//
// The input is a list of already detected changes, written as JSON or as
// Markdown bullets (see ParseChanges). Classify applies the SK090 rules and
// returns a Report that can be rendered as JSON or Markdown. Run implements
// the api-policy command line on top of these functions and performs no
// network access and no environment reads.
package apibreakingchangepolicy
