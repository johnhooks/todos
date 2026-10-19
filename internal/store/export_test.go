package store

import "time"

// SetClock fixes s's time, for tests outside the package that compare two
// stores. A function, not a method, so Service's check of *Store's methods
// does not count it.
func SetClock(s *Store, now func() time.Time) { s.now = now }
