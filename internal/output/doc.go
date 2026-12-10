// Package output serializes docs.links results and maps their status to process
// exit codes.
//
// It is the boundary between the domain contract and a future CLI or embedding
// process. The package performs no scanning, profile loading, family parsing or
// command-line handling.
//
// WriteJSON and WriteFile emit a contract result as canonical JSON. The contract
// encoder already fixes the field set, preserves explicit nulls and empty
// arrays, and orders collections deterministically. This package serializes a
// sorted copy so the caller's slices are never reordered as a side effect.
// PreflightResult and PartialResult construct error results for failures before
// and during a scan.
package output
