package store

import (
	"database/sql/driver"
	"strings"
	"unicode"

	"modernc.org/sqlite"
)

// fold is the one rule for ignoring case, in any script: each rune becomes
// the smallest rune of its simple case folding orbit, so fold(a) == fold(b)
// exactly when strings.EqualFold(a, b). Names are unique by it and search,
// the person and label filters and the name sorts compare by it.
func fold(s string) string {
	return strings.Map(func(r rune) rune {
		least := r
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			least = min(least, f)
		}
		return least
	}, s)
}

// The SQL function is registered before any connection opens, so migrations
// and queries can call fold(...) as well.
func init() {
	err := sqlite.RegisterDeterministicScalarFunction("fold", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		switch v := args[0].(type) {
		case string:
			return fold(v), nil
		case []byte:
			return fold(string(v)), nil
		}
		return args[0], nil
	})
	if err != nil {
		panic("store: registering fold: " + err.Error())
	}
}
