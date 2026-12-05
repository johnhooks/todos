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
	// Preferences are the pages' alone, so they stay out of Service and the
	// HTTP client does not carry them.
	prefs := reflect.TypeFor[Preferences]()
	store := reflect.TypeFor[*Store]()
	for m := range store.Methods() {
		if _, ok := prefs.MethodByName(m.Name); ok || m.Name == "Close" || m.Name == "SchemaVersion" {
			continue
		}
		if _, ok := service.MethodByName(m.Name); !ok {
			t.Errorf("Service lacks %s, which *Store has", m.Name)
		}
	}
}
