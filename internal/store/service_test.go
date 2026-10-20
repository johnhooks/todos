package store

import (
	"reflect"
	"testing"
)

// The compile-time check catches a changed signature, not an operation added
// to *Store alone; this catches that, so every implementation keeps the whole
// surface. Closing and the health check's version are not operations on the
// list.
func TestServiceHasEveryOperation(t *testing.T) {
	t.Parallel()
	service := reflect.TypeFor[Service]()
	store := reflect.TypeFor[*Store]()
	for m := range store.Methods() {
		if m.Name == "Close" || m.Name == "SchemaVersion" {
			continue
		}
		if _, ok := service.MethodByName(m.Name); !ok {
			t.Errorf("Service lacks %s, which *Store has", m.Name)
		}
	}
}
