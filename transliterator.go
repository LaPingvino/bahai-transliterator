// Package transliterator transliterates Arabic and Persian text into the
// Latin orthography used in Bahá'í publications (á/í/ú for long vowels,
// ḥ ṣ ḍ ṭ ẓ for emphatics, ʻ for ʻayn, ' for hamza).
//
// The approach is dictionary-first: curated known terms and the embedded
// common-word dictionaries win, then prefix/article/suffix morphology, then
// a 2000-entry vocalization dictionary, and finally a segment transliterator
// with bigram-based vowel prediction for unvocalized words. Vowel prediction
// for unvocalized text is heuristic; vocalized text is transliterated from
// its marks.
package transliterator

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Language represents the source language.
type Language int

const (
	Arabic Language = iota
	Persian
)

func (l Language) String() string {
	if l == Persian {
		return "Persian"
	}
	return "Arabic"
}

// Dictionary represents the structure of the embedded JSON dictionaries.
type Dictionary struct {
	Metadata struct {
		Version     string `json:"version"`
		Description string `json:"description"`
		LastUpdated string `json:"last_updated"`
	} `json:"metadata"`
	CommonWords           map[string]WordEntry   `json:"common_words"`
	DivineNames           map[string]WordEntry   `json:"divine_names"`
	CommonPhrases         map[string]Pattern     `json:"common_phrases"`
	VowelPatterns         map[string]Pattern     `json:"vowel_patterns"`
	ArticleRules          map[string]interface{} `json:"article_rules"`
	EzafeRules            map[string]interface{} `json:"ezafe_rules"`
	Heuristics            map[string]interface{} `json:"heuristics"`
	VerbalPrefixes        map[string]WordEntry   `json:"verbal_prefixes"`
	Suffixes              map[string]interface{} `json:"suffixes"`
	StressPatterns        map[string]interface{} `json:"stress_patterns"`
	MorphologicalPatterns map[string]interface{} `json:"morphological_patterns"`
	ConsonantChanges      map[string]interface{} `json:"consonant_changes"`
}

// WordEntry represents a dictionary entry.
type WordEntry struct {
	Transliteration string `json:"transliteration"`
	Category        string `json:"category"`
	Notes           string `json:"notes"`
	Root            string `json:"root"`
	Meaning         string `json:"meaning"`
}

// Pattern represents a transliteration pattern.
type Pattern struct {
	Pattern         string `json:"pattern"`
	Transliteration string `json:"transliteration"`
	Notes           string `json:"notes"`
}

// Rule represents a transliteration rule.
type Rule struct {
	Pattern         string   `json:"pattern"`
	Transliteration string   `json:"transliteration"`
	Notes           string   `json:"notes"`
	Examples        []string `json:"examples"`
}

// Embedded data: the dictionaries ship with the library, so New works from
// any working directory (the original read data/*.json relative to cwd).
//
//go:embed data/arabic_dictionary.json
var arabicDictJSON []byte

//go:embed data/persian_dictionary.json
var persianDictJSON []byte

//go:embed data/ar_vowels.json
var vowelDictJSON []byte

//go:embed data/ar_bigrams.json
var bigramJSON []byte

// Transliterator is a dictionary-first Arabic/Persian transliterator.
type Transliterator struct {
	arabicDict  *Dictionary
	persianDict *Dictionary
	arWords     map[string]WordEntry
	faWords     map[string]WordEntry
	known       map[string]string
	vowelDict   map[string]string
	bigrams     map[string]map[string]string
}

// New creates a transliterator with the embedded dictionaries.
func New() (*Transliterator, error) {
	t := &Transliterator{
		arWords:   make(map[string]WordEntry),
		faWords:   make(map[string]WordEntry),
		known:     make(map[string]string),
		vowelDict: make(map[string]string),
		bigrams:   make(map[string]map[string]string),
	}
	t.arabicDict = &Dictionary{}
	if err := json.Unmarshal(arabicDictJSON, t.arabicDict); err != nil {
		return nil, fmt.Errorf("parse Arabic dictionary: %w", err)
	}
	t.persianDict = &Dictionary{}
	if err := json.Unmarshal(persianDictJSON, t.persianDict); err != nil {
		return nil, fmt.Errorf("parse Persian dictionary: %w", err)
	}
	if err := json.Unmarshal(vowelDictJSON, &t.vowelDict); err != nil {
		return nil, fmt.Errorf("parse vowel dictionary: %w", err)
	}
	if err := json.Unmarshal(bigramJSON, &t.bigrams); err != nil {
		return nil, fmt.Errorf("parse bigram data: %w", err)
	}
	for _, e := range []struct {
		dict *Dictionary
		out  map[string]WordEntry
	}{{t.arabicDict, t.arWords}, {t.persianDict, t.faWords}} {
		for _, section := range []map[string]WordEntry{e.dict.CommonWords, e.dict.DivineNames} {
			for word, entry := range section {
				entry.Transliteration = normalizeTranslit(entry.Transliteration)
				e.out[normalizeKnownKey(word)] = entry
			}
		}
	}
	for word, translit := range knownTerms {
		t.known[normalizeKnownKey(word)] = translit
	}
	return t, nil
}

// normalizeTranslit folds macrons (ā ī ū, used in parts of the Persian
// dictionary) to the Bahá'í acute accents (á í ú).
func normalizeTranslit(s string) string {
	r := strings.NewReplacer("ā", "á", "ī", "í", "ū", "ú", "Ā", "Á", "Ī", "Í", "Ū", "Ú")
	return r.Replace(s)
}

type token struct {
	text   string
	isWord bool
}

// tokenize splits text into Arabic-script words and everything else
// (spaces, punctuation, Latin text), preserving the latter verbatim.
// Arabic punctuation and digits are mapped in the non-word tokens.
func tokenize(text string) []token {
	var toks []token
	var cur strings.Builder
	curWord := false
	flush := func() {
		if cur.Len() > 0 {
			toks = append(toks, token{cur.String(), curWord})
			cur.Reset()
		}
	}
	for _, r := range text {
		w := isWordRune(r)
		if cur.Len() > 0 && w != curWord {
			flush()
		}
		curWord = w
		if !w {
			r = mapNonWordRune(r)
		}
		cur.WriteRune(r)
	}
	flush()
	return toks
}

func isWordRune(r rune) bool {
	if r == '‌' || r == 'ـ' { // ZWNJ, tatweel
		return true
	}
	if r >= 0x0620 && r <= 0x065F {
		return true
	}
	if r >= 0x0670 && r <= 0x06D5 {
		return true
	}
	if r >= 0x06FA && r <= 0x06FF {
		return true
	}
	return false
}

func mapNonWordRune(r rune) rune {
	switch r {
	case '،':
		return ','
	case '؛':
		return ';'
	case '؟':
		return '?'
	}
	if r >= '٠' && r <= '٩' {
		return '0' + (r - '٠')
	}
	if r >= '۰' && r <= '۹' {
		return '0' + (r - '۰')
	}
	return r
}

type wordContext struct {
	lang          Language
	prevWord      string
	nextWord      string
	hasNext       bool
	sentenceFinal bool
	fromVowelDict bool
}

// Transliterate transliterates text from the given language, preserving
// punctuation, spacing and line breaks.
func (t *Transliterator) Transliterate(text string, lang Language) string {
	toks := tokenize(text)
	results := make([]string, len(toks))
	for i, tok := range toks {
		if !tok.isWord {
			results[i] = tok.text
			continue
		}
		ctx := wordContext{lang: lang, sentenceFinal: true}
		for j := i + 1; j < len(toks); j++ {
			if toks[j].isWord {
				if j == i+2 && strings.Trim(toks[i+1].text, " ") == "" {
					ctx.nextWord = toks[j].text
					ctx.hasNext = true
					ctx.sentenceFinal = false
				}
				break
			}
			if strings.ContainsAny(toks[j].text, ".!?؟\n") {
				break
			}
			if strings.Trim(toks[j].text, " ") != "" {
				ctx.sentenceFinal = false
				break
			}
		}
		if i >= 2 && toks[i-2].isWord && strings.Trim(toks[i-1].text, " ") == "" {
			ctx.prevWord = toks[i-2].text
		}
		res := t.transliterateWord(tok.text, ctx)
		if sentenceStart(toks, i) {
			res = capitalize(res)
		}
		results[i] = res
	}
	// Liaison (waṣl): a word ending in a vowel joins a following definite
	// article or Alláh with an apostrophe, dropping the article's a:
	// anta + al-Muhayminu -> anta'l-Muhayminu, illá + Alláh -> illá'lláh,
	// fí + ad-dunyá -> fí'd-dunyá.
	for i, tok := range toks {
		if !tok.isWord || i < 2 || toks[i-1].isWord || !toks[i-2].isWord {
			continue
		}
		if strings.Trim(toks[i-1].text, " ") != "" {
			continue
		}
		if endsInVowel(results[i-2]) && isArticleForm(results[i]) {
			results[i-1] = "'"
			results[i] = results[i][1:] // drop the article's initial a
			continue
		}
		// Title construct: Lawḥ-i-Aḥmad, Kitáb-i-Aqdas.
		if (results[i-2] == "lawḥ" || results[i-2] == "kitáb" ||
			results[i-2] == "Lawḥ" || results[i-2] == "Kitáb") &&
			len(results[i]) > 0 && results[i][0] >= 'A' && results[i][0] <= 'Z' ||
			(results[i-2] == "lawḥ" || results[i-2] == "kitáb") &&
				(results[i] == "Aḥmad" || results[i] == "Aqdas" || results[i] == "Íqán") {
			results[i-2] = capitalize(results[i-2])
			results[i-1] = "-i-"
			continue
		}
		// Persian sá'ilí-st, faqírí-st.
		if lang == Persian && results[i] == "ast" &&
			strings.HasSuffix(results[i-2], "í") {
			results[i-1] = "-"
			results[i] = "st"
		}
	}
	return strings.Join(results, "")
}

func sentenceStart(toks []token, i int) bool {
	if i == 0 {
		return true
	}
	if toks[i-1].isWord {
		return false
	}
	prev := toks[i-1].text
	if strings.ContainsAny(prev, ".!?؟\n#") {
		return true
	}
	if i == 1 && strings.Trim(prev, " \t\"“(*") == "" {
		return true
	}
	return false
}

func capitalize(s string) string {
	for i, r := range s {
		if r == 'ʻ' || r == '\'' {
			continue
		}
		if unicode.IsLetter(r) {
			return s[:i] + string(unicode.ToUpper(r)) + s[i+utf8.RuneLen(r):]
		}
	}
	return s
}

func endsInVowel(s string) bool {
	if s == "" {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(s)
	return strings.ContainsRune("aiuáíú", r)
}

// isArticleForm reports whether a transliterated word begins with the
// definite article (al-, assimilated aC-) or is Alláh.
func isArticleForm(s string) bool {
	if strings.HasPrefix(s, "Alláh") || strings.HasPrefix(s, "alladhí") ||
		strings.HasPrefix(s, "allatí") || strings.HasPrefix(s, "alladhín") {
		return true
	}
	if len(s) < 3 || (s[0] != 'a' && s[0] != 'A') {
		return false
	}
	rest := s[1:]
	if strings.HasPrefix(rest, "l-") {
		return true
	}
	for _, d := range []string{"sh-", "th-", "dh-"} {
		if strings.HasPrefix(rest, d) {
			return true
		}
	}
	r, size := utf8.DecodeRuneInString(rest)
	return size < len(rest) && rest[size] == '-' && strings.ContainsRune("tdrzsnlṣḍṭẓ", r)
}
