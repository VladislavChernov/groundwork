// Package profile loads, normalizes and preflight-validates the separate
// machine-readable docs.links profile file.
//
// The package owns the JSON decoding of the profile's concrete family
// declarations, because contract.FamilyDeclaration intentionally models only
// the stable identifier and mode. Syntax patterns, target catalogs and
// resolution rules stay opaque JSON here; they are canonicalized into the
// structural strings carried by contract.FamilyBinding for approval checks.
//
// Responsibilities of this package:
//
//   - decode a profile from JSON and map malformed input to invalid_profile;
//   - validate metadata, status and the draft/approved boundary;
//   - compare approval.profile_version, normalized scope bindings and
//     scan-affecting family bindings;
//   - report a stale approval as profile_approval_stale;
//   - normalize and validate root-relative source selectors;
//   - select an effective root from request, configuration and discovery
//     inputs without falling back to a lower-precedence source.
//
// This package does not read source documents, run discovery, implement a
// scanner, parse pattern notation, or model a CLI. Root discovery scanning is
// represented as an already-computed DiscoveryOutcome. Filesystem access is
// injected through RootInput.CheckRoot.
package profile
