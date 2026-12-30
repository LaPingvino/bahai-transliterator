package transliterator

import (
	"regexp"
	"strings"
)

// Options controls optional output styling. The zero value
// reproduces Transliterate's output byte for byte.
type Options struct {
	// UnderlineDigraphs underlines sh kh gh ch zh th dh — each
	// writes one Arabic/Persian letter — as in printed Bahá'í
	// books, using combining low line U+0332 under each letter
	// (s̲h̲). Off by default.
	//
	// Heuristic limit: this runs on the finished
	// transliteration, so an accidental s+h etc. across a
	// morpheme boundary looks the same as a true digraph;
	// known cases are excepted (tashíl تسهيل, ishál إسهال).
	// Hyphenated boundaries (as-h…) never match. Assimilated
	// article forms (ash-shams) underline both copies — both
	// write the sun letter.
	UnderlineDigraphs bool
}

// TransliterateWithOptions is Transliterate with output options.
func (t *Transliterator) TransliterateWithOptions(text string, lang Language, opts Options) string {
	out := t.Transliterate(text, lang)
	if opts.UnderlineDigraphs {
		out = underlineDigraphs(out)
	}
	return out
}

var (
	digraphWordRE = regexp.MustCompile(`[A-Za-záíúÁÍÚḀ-ỿ'ʻ-]+`)
	digraphRE     = regexp.MustCompile(`(?i)(sh|kh|gh|ch|zh|th|dh)`)
)

var digraphExceptions = map[string]bool{
	"tashíl": true,
	"ishál":  true,
	"mushil": true,
}

func underlineDigraphs(s string) string {
	return digraphWordRE.ReplaceAllStringFunc(s, func(word string) string {
		if digraphExceptions[strings.ToLower(word)] {
			return word
		}
		return digraphRE.ReplaceAllStringFunc(word, func(d string) string {
			r := []rune(d)
			return string(r[0]) + "̲" + string(r[1]) + "̲"
		})
	})
}
