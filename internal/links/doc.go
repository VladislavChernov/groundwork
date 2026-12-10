// Package links contains the profile-driven reference-family detection and
// resolution engine for docs.links.
//
// The package knows no built-in family identifiers, syntaxes, catalogs or
// resolution rules. A profile loader compiles each profile-declared family
// syntax into a Detector and each enabled family's resolution rule into a
// Resolver; the engine only applies those abstractions and maps their outcome
// to the stable contract findings and counters.
//
// The engine does not read files, load profiles, select source scope, write
// JSON or decide process exit codes. Callers supply root-relative source
// documents and combine the returned findings, errors and counters with the
// scope package's selection and excluded-source data. A source file that a
// caller cannot read must be omitted from the supplied documents and reported
// separately as input_unreadable; it is not an engine finding.
package links
