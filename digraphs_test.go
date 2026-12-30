package transliterator

import "testing"

// Underlined digraphs (Bahá'í print convention): configurable,
// off by default. Plain text uses combining low line U+0332
// under each digraph letter.
func TestUnderlineDigraphs(t *testing.T) {
	tr, err := New()
	if err != nil {
		t.Fatal(err)
	}
	const u = "̲"
	cases := []struct{ in, want string }{
		{"شمس", "S" + u + "h" + u + "ams"},
		{"خدا", "K" + u + "h" + u + "udá"},
		{"ذلیل", "D" + u + "h" + u + "ilíl"},
		{"تسهیل", "Tashíl"}, // accidental s+h, excepted
	}
	for _, c := range cases {
		got := tr.TransliterateWithOptions(c.in, AutoDetectLanguage(c.in),
			Options{UnderlineDigraphs: true})
		if got != c.want {
			t.Errorf("%q: got %q, want %q", c.in, got, c.want)
		}
	}
}

func TestUnderlineDigraphsOffByDefault(t *testing.T) {
	tr, err := New()
	if err != nil {
		t.Fatal(err)
	}
	in := "الشمس و خدا"
	plain := tr.Transliterate(in, Arabic)
	off := tr.TransliterateWithOptions(in, Arabic, Options{})
	if plain != off {
		t.Errorf("default %q != explicit off %q", plain, off)
	}
	for _, r := range plain {
		if r == '̲' {
			t.Errorf("combining low line in default output %q", plain)
		}
	}
}
