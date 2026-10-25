package store

import "todos/internal/errs"

// MaxRevision is the largest integer every JSON client can represent exactly.
const MaxRevision int64 = 9007199254740991

// CheckRevision validates a supplied write precondition at every entry point.
func CheckRevision(revision int64) error {
	if revision < 1 || revision > MaxRevision {
		return errs.Field("if_revision", "if_revision must be an integer from 1 through 9007199254740991.")
	}
	return nil
}
