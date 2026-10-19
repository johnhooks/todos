package httpapi

import (
	"fmt"
	"strconv"

	"todos/internal/errs"
)

// pathID reads an id from a path. Only plain decimal digits are an id, so
// 0x10, 1e1 or 01 is refused rather than read as some other number.
func pathID(value, key string) (int64, error) {
	refuse := errs.Field(key, fmt.Sprintf("%s must be a whole number above 0, written in digits.", key))
	if value == "" || value[0] == '0' {
		return 0, refuse
	}
	for _, c := range value {
		if c < '0' || c > '9' {
			return 0, refuse
		}
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, refuse
	}
	return n, nil
}
