package docslinks

import "github.com/VladislavChernov/groundwork/internal/contract"

// compileError is a profile or configuration problem found while compiling one
// family payload into a links.Family.
//
// The pipeline converts it into a contract.Error with the family identifier and
// stops before scanning.
type compileError struct {
	Kind    contract.ErrorKind
	Message string
}

// Error implements error.
func (e *compileError) Error() string {
	return e.Message
}
