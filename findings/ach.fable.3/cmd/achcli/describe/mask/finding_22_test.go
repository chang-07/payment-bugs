package mask

import (
	"testing"
	"unicode/utf8"
)

// Name keeps the first two characters of every word that is longer than three
// characters and masks the rest. Characters, not bytes, have to be counted,
// otherwise names with accents or non-Latin letters are damaged.
func TestFinding22_NameKeepsFirstTwoCharacters(t *testing.T) {
	// Control with plain ASCII data.
	if got := Name("John Smith"); got != "Jo** Sm***" {
		t.Fatalf("test setup: Name(%q)=%q", "John Smith", got)
	}

	if got, want := Name("Éloïse Doe"), "Él**** ***"; got != want {
		t.Errorf("Name(%q)=%q, want %q", "Éloïse Doe", got, want)
	}
	if got, want := Name("Ünsal Öztürk"), "Ün*** Öz****"; got != want {
		t.Errorf("Name(%q)=%q, want %q", "Ünsal Öztürk", got, want)
	}
}

func TestFinding22_NameReturnsValidText(t *testing.T) {
	got := Name("日本語テキスト")
	if !utf8.ValidString(got) {
		t.Errorf("Name returned invalid UTF-8: %q", got)
	}
	if want := "日本*****"; got != want {
		t.Errorf("Name(%q)=%q, want %q", "日本語テキスト", got, want)
	}
}
