package httpapi

import (
	"errors"
	"testing"

	"todos/internal/errs"
)

func TestPathID(t *testing.T) {
	t.Parallel()
	for _, ok := range []struct {
		in   string
		want int64
	}{{"1", 1}, {"16", 16}, {"9223372036854775807", 9223372036854775807}} {
		if got, err := pathID(ok.in, "id"); err != nil || got != ok.want {
			t.Errorf("pathID(%q) = %d, %v; want %d", ok.in, got, err, ok.want)
		}
	}
	for _, bad := range []string{"", "0", "01", "0x10", "1e1", "-1", "+1", " 1", "1.0", "9223372036854775808", "١٢"} {
		_, err := pathID(bad, "other")
		if !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != "other" {
			t.Errorf("pathID(%q) error = %v, want invalid naming other", bad, err)
		}
	}
}
