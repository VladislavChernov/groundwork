// Package scope contains the root-selection and root-relative source-selector
// domain services for docs.links.
//
// The package owns no scanning and no profile loading. Root discovery depends
// only on the minimal FileSystem interface, so tests and embedders can replace
// it with an in-memory implementation. Discovery walks downward from an
// explicitly configured search base; it never searches the current working
// directory or parent directories. Selectors are matched against root-relative
// document paths supplied by the caller; the package never enumerates a real
// repository.
package scope
