// Package contract contains the stack-neutral domain vocabulary shared by the
// docs.links profile loader, validator, scanner and result builder.
//
// The package intentionally contains no filesystem access, profile loading,
// family parsing, command-line handling or output packaging. Reference family
// identifiers are plain strings: the core has no closed family enum, and no
// identifier (including values such as "br") is special. A family's syntax,
// target catalog and resolution rules are supplied by the active profile.
//
// The result types model the stable JSON contract. Their encoders always emit
// the documented field set, including explicit nulls and empty arrays, and
// canonicalize array order on marshaling so equal inputs produce equivalent
// output.
package contract
