package store

import (
	"context"
	"strings"
	"testing"
)

func TestFold(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		a, b string
	}{
		{name: "ASCII", a: "Billing", b: "bILLING"},
		{name: "accented Latin", a: "Équipe", b: "équipe"},
		{name: "umlaut", a: "ÜBER", b: "über"},
		{name: "Greek final sigma", a: "ΟΔΟΣ", b: "οδος"},
		{name: "Greek sigma forms", a: "σ", b: "ς"},
		{name: "Cyrillic", a: "Привет", b: "пРИВЕТ"},
		{name: "Kelvin sign", a: "\u212a", b: "k"},
		{name: "different letters", a: "Équipe", b: "Equipe"},
		{name: "sharp s is not SS", a: "ß", b: "SS"},
		{name: "different lengths", a: "ab", b: "abc"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, want := fold(tt.a) == fold(tt.b), strings.EqualFold(tt.a, tt.b); got != want {
				t.Errorf("fold(%q) == fold(%q) is %v, EqualFold is %v", tt.a, tt.b, got, want)
			}
		})
	}
}

func TestFoldInSQL(t *testing.T) {
	t.Parallel()
	s, _ := newTestStore(t)
	var got string
	if err := s.db.QueryRowContext(context.Background(), `SELECT fold('ÉQUIPE')`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != fold("équipe") {
		t.Errorf("fold('ÉQUIPE') = %q, want %q", got, fold("équipe"))
	}
}
