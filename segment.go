package transliterator

import "strings"

// Segment transliteration: letter-by-letter with context rules for the
// carrier letters ا و ی, shadda doubling, hamza carriers, ة, and Persian
// final silent ه and ezafe. Unvocalized words then get predicted vowels
// inserted into consonant clusters using bigram statistics.

type letterUnit struct {
	letter rune
	marks  []rune
}

func parseLetters(word string) []letterUnit {
	var units []letterUnit
	for _, r := range word {
		if isTashkeel(r) {
			if len(units) > 0 {
				units[len(units)-1].marks = append(units[len(units)-1].marks, r)
			}
			continue
		}
		units = append(units, letterUnit{letter: r})
	}
	return units
}

func (u letterUnit) vowel() string {
	for _, m := range u.marks {
		switch m {
		case 'َ':
			return "a"
		case 'ِ':
			return "i"
		case 'ُ':
			return "u"
		case 'ً':
			return "an"
		case 'ٍ':
			return "in"
		case 'ٌ':
			return "un"
		case 'ٰ':
			return "á"
		}
	}
	return ""
}

func (u letterUnit) has(mark rune) bool {
	for _, m := range u.marks {
		if m == mark {
			return true
		}
	}
	return false
}

var baseLetters = map[rune]string{
	'ب': "b", 'پ': "p", 'ت': "t", 'ث': "th", 'ج': "j", 'چ': "ch",
	'ح': "ḥ", 'خ': "kh", 'د': "d", 'ذ': "dh", 'ر': "r", 'ز': "z",
	'ژ': "zh", 'س': "s", 'ش': "sh", 'ص': "ṣ", 'ض': "ḍ", 'ط': "ṭ",
	'ظ': "ẓ", 'ع': "ʻ", 'غ': "gh", 'ف': "f", 'ق': "q", 'ك': "k",
	'ک': "k", 'گ': "g", 'ل': "l", 'م': "m", 'ن': "n", 'ه': "h",
	'ڤ': "v",
}

// outUnit is one sound unit of segment output; orig is the source letter
// (for bigram lookup) and vowel marks syllable nuclei.
type outUnit struct {
	text  string
	orig  rune
	vowel bool
}

func (t *Transliterator) segment(word string, ctx wordContext) string {
	units := parseLetters(word)
	if len(units) == 0 {
		return ""
	}
	vocalized := hasVowelMark(word)
	var out []outUnit
	prevVowel := "" // last emitted vowel: a i u á í ú aw ay
	prevBase := ""

	emit := func(text string, orig rune, isVowel bool) {
		if text == "" {
			return
		}
		out = append(out, outUnit{text, orig, isVowel})
		if isVowel {
			prevVowel = text
		} else {
			prevBase = text
			prevVowel = ""
		}
	}
	// replacePrevVowel turns a preceding short vowel into its long form
	// (a + ا -> á, u + و -> ú, i + ی -> í).
	replacePrevVowel := func(long string, orig rune) {
		if len(out) > 0 && out[len(out)-1].vowel {
			out = out[:len(out)-1]
		}
		emit(long, orig, true)
	}

	for i, u := range units {
		c := u.letter
		v := u.vowel()
		shadda := u.has('ّ')
		next := rune(0)
		if i+1 < len(units) {
			next = units[i+1].letter
		}
		isFinal := i == len(units)-1

		switch c {
		case 'ا', 'ٱ':
			switch {
			case v != "" && v != "á":
				// Carrier with its own vowel: اَ a, اِ i, اُ u.
				emit(v, c, true)
			case i == 0:
				// Initial alif: a, or í before ی+consonant (ایران Írán,
				// ایمان ímán) unless ی carries shadda/fatha (ایّام ayyám).
				if next == 'ی' || next == 'ي' {
					nu := units[i+1]
					if !nu.has('ّ') && nu.vowel() == "" && i+2 < len(units) {
						emit("í", c, true)
						units[i+1].letter = 0 // consumed
						continue
					}
				}
				emit("a", c, true)
			case prevVowel == "a":
				replacePrevVowel("á", c)
			case prevVowel == "á":
				// silent
			default:
				// Alif after a consonant (or i/u) is long á:
				// کتاب kitáb, عالم ʻálam, سلام salám, دعا duʻá.
				emit("á", c, true)
			}
			continue
		case 'آ':
			emit("á", c, true)
			continue
		case 'أ', 'إ':
			if i == 0 {
				if v != "" {
					emit(v, c, true)
				} else if c == 'إ' {
					emit("i", c, true)
				} else {
					emit("a", c, true)
				}
			} else {
				// Medial hamza: شأن sha'n, تأييد ta'yíd, أسألك as'aluka.
				emit("'", c, false)
				if v != "" {
					emit(v, c, true)
				}
			}
			continue
		case 'ء', 'ؤ', 'ئ':
			// Hamza carriers are silent; the hamza and its vowel remain:
			// مؤمن mu'min, سائل sá'il, شفائي shifá'í, رؤوس ru'ús.
			if i == 0 {
				if v != "" {
					emit(v, c, true)
				} else if c == 'ؤ' {
					emit("u", c, true)
				} else {
					emit("i", c, true)
				}
				continue
			}
			emit("'", c, false)
			if v != "" {
				emit(v, c, true)
			} else if c == 'ئ' && next != 'ی' && next != 'ي' {
				emit("i", c, true)
			} else if c == 'ؤ' && next != 'و' {
				// sukun-like: mu'min, no vowel
			}
			continue
		case 'ى':
			emit("á", c, true)
			continue
		case 'ۀ':
			// Heh with hamza: ezafe carrier, خانۀ kháníy-i, نملۀ namliy-i.
			emit("iy", c, true)
			if ctx.hasNext && ctx.lang == Persian {
				emit("-i", c, false)
			}
			continue
		case 'ة':
			switch {
			case v != "":
				emit("t", c, false)
				emit(v, c, true)
			case ctx.hasNext && nextWordIsArticle(ctx.nextWord):
				// Construct state: رحمة الله raḥmatu'lláh.
				emit("tu", c, true)
			case ctx.lang == Persian:
				emit("ih", c, true)
			default:
				emit("h", c, false) // pausal: رحمة raḥmah
			}
			continue
		case 'و':
			if shadda {
				emit("ww", c, false)
				if v != "" {
					emit(v, c, true)
				}
				continue
			}
			if v != "" {
				// Consonantal w/v with its vowel: وَ wa, وِ wi.
				if ctx.lang == Persian && i > 0 {
					emit("v", c, false)
				} else if ctx.lang == Persian {
					emit("v", c, false)
				} else {
					emit("w", c, false)
				}
				emit(v, c, true)
				continue
			}
			switch {
			case prevVowel == "u":
				replacePrevVowel("ú", c)
			case prevVowel == "a":
				emit("w", c, false) // diphthong aw: توفیق tawfíq, او aw
				prevVowel = "aw"
			case prevVowel == "á" || prevVowel == "í" || prevVowel == "ú":
				if ctx.lang == Persian {
					emit("v", c, false) // آواز áváz
				} else {
					emit("w", c, false)
				}
			case i == 0:
				if ctx.lang == Persian {
					// او ú, واحد váḥid (known), وقت vaqt (known);
					// otherwise va- predicted.
					if next == 0 {
						emit("ú", c, true)
					} else {
						emit("va", c, true)
						prevVowel = "a"
					}
				} else {
					emit("wa", c, true)
					prevVowel = "a"
				}
			case ctx.lang == Persian && (next == 'ا' || next == 'آ'):
				emit("v", c, false) // توانا taváná, گواهی guváhí, روان ruván
			case ctx.lang == Persian && next == 'ی':
				emit("ú", c, true) // روی rúy (ی after ú is y)
			default:
				emit("ú", c, true) // نور núr, روح rúḥ, بود búd, تو tú
			}
			continue
		case 'ی', 'ي':
			if c == 0 {
				continue
			}
			if shadda {
				emit("yy", c, false)
				if v != "" {
					emit(v, c, true)
				}
				continue
			}
			if v != "" {
				emit("y", c, false)
				emit(v, c, true)
				continue
			}
			switch {
			case prevVowel == "i":
				replacePrevVowel("í", c)
			case prevVowel == "á" || prevVowel == "ú" || prevVowel == "í":
				emit("y", c, false) // خدای Khudáy, فنای fanáy, روی rúy
			case prevVowel == "a":
				emit("y", c, false) // diphthong ay: حسین Ḥusayn, غیب ghayb
				prevVowel = "ay"
			case i == 0:
				emit("y", c, false) // یزدان Yazdán, یک yik (cluster vowel)
			case next == 'ا' || next == 'آ' || next == 'و':
				emit("y", c, false) // بیان bayán, حیات ḥayát, زیارت ziyárat
			default:
				emit("í", c, true) // کریم karím, دین dín, کنیز kaníz
			}
			continue
		}

		base, ok := baseLetters[c]
		if !ok {
			continue
		}
		// Persian final silent ه: خانه kháníh, کرده kardih, آنچه ánchih;
		// after a long vowel it is h: راه ráh, گناه gunáh.
		if c == 'ه' && isFinal && ctx.lang == Persian && v == "" &&
			prevVowel != "á" && prevVowel != "ú" && prevVowel != "í" {
			emit("ih", c, true)
			continue
		}
		// خانه kháníh, دانه dánih: final نه after á is níh.
		if c == 'ه' && isFinal && ctx.lang == Persian && v == "" &&
			prevVowel == "á" && i > 0 && units[i-1].letter == 'ن' {
			emit("íh", c, true)
			continue
		}
		if shadda && base != prevBase {
			base = base + base // whole digraph: shsh, khkh, ll, bb
		}
		emit(base, c, false)
		if v != "" {
			// Persian final kasra is ezafe: کنیزِ kaníz-i, بحرِ baḥr-i.
			if isFinal && ctx.lang == Persian && v == "i" {
				emit("-i", c, false)
			} else {
				emit(v, c, true)
			}
		}
	}

	if !vocalized {
		out = t.breakClusters(out, ctx.lang)
	}
	var b strings.Builder
	for _, u := range out {
		b.WriteString(u.text)
	}
	res := b.String()
	// Pausal: drop a final short case vowel / tanwín at sentence end
	// (الحكيمُ al-Ḥakím, كريمٍ karím), keeping -an spelled with alif
	// handled in adjustFinal.
	if ctx.sentenceFinal {
		res = stripPausal(res)
	}
	// Persian ezafe after final áy: ای خدای مهربان Ay Khudáy-i mihrabán.
	if ctx.lang == Persian && ctx.hasNext && strings.HasSuffix(res, "áy") &&
		!isFunctionWord(ctx.nextWord) {
		res += "-i"
	}
	return res
}

func stripPausal(s string) string {
	for _, suf := range []string{"in", "un"} {
		if strings.HasSuffix(s, suf) && len(s) > len(suf)+2 {
			return s[:len(s)-len(suf)]
		}
	}
	if strings.HasSuffix(s, "u") || strings.HasSuffix(s, "i") {
		return s[:len(s)-1]
	}
	// Accusative -a drops pausally for article nouns and oblique plurals
	// (al-mukhliṣína -> al-mukhliṣín), not for verbs/pronouns (qála, innaka).
	if strings.HasSuffix(s, "a") &&
		(isArticleForm(s) || strings.HasSuffix(s, "ína") ||
			strings.HasSuffix(s, "ána") || strings.HasSuffix(s, "úna")) {
		return s[:len(s)-1]
	}
	return s
}

func nextWordIsArticle(word string) bool {
	letters := []rune(stripTashkeel(word))
	return len(letters) >= 2 && letters[0] == 'ا' && letters[1] == 'ل'
}

func isFunctionWord(word string) bool {
	switch stripTashkeel(word) {
	case "و", "را", "است", "بود", "شد", "می", "نمی", "که", "چه",
		"از", "در", "به", "با", "مبادا", "باید": // prepositions never take ezafe
		return true
	}
	return false
}

// breakClusters inserts predicted vowels into consonant clusters of
// unvocalized words, choosing the vowel from bigram statistics:
// گردم gardam, نمايم namáyam, کنی kuní, اسمت ismat (known), کتاب kitáb
// (known). Final clusters stay: قلب qalb, نفس nafs, علم ʻilm.
func (t *Transliterator) breakClusters(units []outUnit, lang Language) []outUnit {
	bg := t.bigrams["ar"]
	if lang == Persian {
		bg = t.bigrams["fa"]
	}
	var out []outUnit
	consRun := 0
	for i, u := range units {
		if u.vowel || u.text == "-" || u.text == "-i" {
			consRun = 0
			out = append(out, u)
			continue
		}
		consRun++
		out = append(out, u)
		atStart := consRun == 1 && (i == 0 || units[i-1].vowel)
		if (consRun >= 2 || atStart) && i+1 < len(units) && !units[i+1].vowel &&
			units[i+1].text != "-i" {
			vowel := "a"
			if bg != nil {
				if v, ok := bg[string(u.orig)+string(units[i+1].orig)]; ok {
					vowel = v
				} else if atStart && i > 0 {
					if v, ok := bg["^"+string(u.orig)]; ok {
						vowel = v
					}
				}
			}
			out = append(out, outUnit{vowel, 0, true})
			consRun = 0
		}
	}
	return out
}
