package transliterator

import "strings"

// transliterateWord transliterates one Arabic-script word. Lookup order:
// language overrides and dictionaries, known terms, compound/article/prefix
// morphology, the vocalization dictionary, suffix morphology, and finally
// segment transliteration with vowel prediction.
func (t *Transliterator) transliterateWord(word string, ctx wordContext) string {
	res := t.transliterateWordInner(word, ctx)
	return t.constructAdjust(word, res, ctx)
}

// constructAdjust appends the construct-state vowel before a following
// article (anta'l-Muhayminu'l-Qayyúm, jamíʻu'l-alsun, malika'l-mulúk)
// and the Persian ezafe before a pronoun or possessive noun when it is
// unwritten (ayyám-i tú, Parvardigár-i man, ism-i karímat, ẓill-i khibá').
func (t *Transliterator) constructAdjust(word, res string, ctx wordContext) string {
	if !ctx.hasNext || res == "" || endsInVowel(res) {
		return res
	}
	if strings.HasSuffix(res, "-i") || strings.HasSuffix(res, "h") && res == "Alláh" {
		return res
	}
	next := stripTashkeel(ctx.nextWord)
	if nextWordIsArticle(ctx.nextWord) {
		if isFunctionWord(word) || stripTashkeel(word) == "الله" {
			return res
		}
		// An article word before another article word takes a case vowel
		// only in predicate/genitive position (anta'l-Muhayminu'l-Qayyúm,
		// Bismihi'l-Muhaymini'l-Qayyúm), not in apposition
		// (ar-Raḥmán ar-Raḥím).
		if nextWordIsArticle(word) {
			switch stripTashkeel(ctx.prevWord) {
			case "أنت", "انت", "بسمه", "هو", "هذا", "هذه":
			default:
				return res
			}
		}
		vowel := "u"
		prev := stripTashkeel(ctx.prevWord)
		if prev == "بسمه" || prev == "في" || prev == "فی" || prev == "من" ||
			prev == "على" || prev == "علی" || prev == "إلى" || prev == "الی" ||
			strings.HasSuffix(prev, "ِ") {
			vowel = "i"
		}
		return res + vowel
	}
	if ctx.lang != Persian {
		return res
	}
	if isFunctionWord(word) || isVerbWord(word) {
		return res
	}
	switch next {
	case "من", "تو", "او", "ما", "شما", "ایشان", "خود":
		return res + "-i"
	}
	// Ezafe before a noun carrying a possessive suffix: ism-i karímat.
	if strings.HasSuffix(next, "ت") && !isVerbWord(ctx.nextWord) &&
		len([]rune(next)) >= 4 {
		return res + "-i"
	}
	// Construct nouns: ẓill-i khibá', ism-i ..., baḥr-i ..., dil-i ...
	switch stripTashkeel(word) {
	case "ظل", "اسم", "بحر", "قصد", "باب", "دل", "جان", "سر", "روی",
		"سوی", "پیش", "زیر", "میان", "نزد", "برای", "دست", "چشم",
		"پسران", "ثوب", "سطر", "اسطر", "لوح", "قلم", "ساذج":
		if !isFunctionWord(ctx.nextWord) && !isVerbWord(ctx.nextWord) {
			return res + "-i"
		}
	}
	return res
}

func isVerbWord(word string) bool {
	switch stripTashkeel(word) {
	case "است", "بود", "شد", "کرد", "گفت", "دار", "نما", "فرما", "شو",
		"باش", "ده", "گیر", "کن", "خواهد", "نخواهد", "می", "نمی",
		"فرمائی", "فرمایی", "کنی", "نمائی", "نمایی", "دهی", "آید",
		"شود", "داشت", "رفت", "گرفت", "نشست", "خواست", "دید", "آمد",
		"بردارید", "باید", "مبادا", "گذاشت", "بهلاکت":
		return true
	}
	return false
}

func (t *Transliterator) transliterateWordInner(word string, ctx wordContext) string {
	word = strings.ReplaceAll(word, "ـ", "") // tatweel
	word = strings.ReplaceAll(word, "ٱ", "ا")
	if word == "" {
		return ""
	}
	if strings.Contains(word, "‌") {
		return t.transliterateZWNJ(word, ctx)
	}
	if !ctx.fromVowelDict {
		// لا إله إلا ... : iláh takes the accusative after lá.
		// Embedded Arabic: من after an article noun is min, not
		// Persian man (al-júdu min khiṣálí).
		if stripTashkeel(word) == "من" &&
			strings.HasPrefix(stripTashkeel(ctx.prevWord), "ال") {
			return "min"
		}
		if stripTashkeel(ctx.prevWord) == "لا" &&
			(normalizeKnownKey(word) == "اله" || normalizeKnownKey(word) == "إله") {
			return "iláha"
		}
		if hit, ok := t.lookupWord(word, ctx.lang); ok {
			// Vocalized مُلك is mulk, not malik.
			if stripTashkeel(word) == "ملک" || stripTashkeel(word) == "ملك" {
				if strings.Contains(word, "ُ") {
					hit = "mulk"
				}
			}
			// Vocative: yá Iláha, ay Iláh-i man.
			prev := stripTashkeel(ctx.prevWord)
			if (prev == "يا" || prev == "یا" || prev == "ای") &&
				(normalizeKnownKey(word) == "اله" || normalizeKnownKey(word) == "إله") {
				hit = "Iláh"
			}
			return adjustFinal(word, hit, ctx)
		}
		if res, ok := t.internalArticleCompound(word, ctx); ok {
			return res
		}
		if res, ok := t.prefixSplit(word, ctx); ok {
			return res
		}
	}
	if res, ok := t.articleSplit(word, ctx); ok {
		return res
	}
	if !ctx.fromVowelDict {
		if res, ok := t.vowelDictLookup(word, ctx); ok {
			return res
		}
		if res, ok := t.suffixSplit(word, ctx); ok {
			return res
		}
	}
	return t.segment(word, ctx)
}

// lookupWord checks language overrides, the language dictionary, known
// terms, then the other language's dictionary.
func (t *Transliterator) lookupWord(word string, lang Language) (string, bool) {
	key := normalizeKnownKey(word)
	// أَلْحَمْدُ / إِلْ... spellings of the article fold to ال...
	if strings.HasPrefix(key, "أل") || strings.HasPrefix(key, "إل") {
		key = "ال" + key[len("أل"):]
	}
	if hit, ok := langOverrides[lang][key]; ok {
		return hit, true
	}
	langDict, otherDict := t.arWords, t.faWords
	if lang == Persian {
		langDict, otherDict = t.faWords, t.arWords
	}
	if entry, ok := langDict[key]; ok {
		return entry.Transliteration, true
	}
	if hit, ok := t.known[key]; ok {
		return hit, true
	}
	if entry, ok := otherDict[key]; ok {
		return entry.Transliteration, true
	}
	return "", false
}

func (t *Transliterator) knownOrDict(word string, lang Language) bool {
	_, ok := t.lookupWord(word, lang)
	return ok
}

// finalMark returns the vowel/tanwín mark on the last letter, if any:
// one of "a", "i", "u", "an", "in", "un", or "".
func finalMark(word string) string {
	runes := []rune(word)
	for i := len(runes) - 1; i >= 0; i-- {
		switch runes[i] {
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
		case 'ّ', 'ْ', 'ٰ':
			continue
		default:
			return ""
		}
	}
	return ""
}

func lastLetter(word string) rune {
	runes := []rune(stripTashkeel(word))
	if len(runes) == 0 {
		return 0
	}
	return runes[len(runes)-1]
}

// adjustFinal reconciles a dictionary/known hit with the word's explicit
// final vowel or tanwín and with pausal (sentence-final) dropping:
// Alláh + ُ -> Alláhu medially, Alláh finally; al-ḥamd + ُ -> al-ḥamdu;
// raḥmah (ة) + ُ -> raḥmatu (construct t); karíman -> karím finally.
// A Persian final kasra is the ezafe: sizávár + ِ -> sizávár-i.
func adjustFinal(word, hit string, ctx wordContext) string {
	mark := finalMark(word)
	if mark == "" && lastLetter(word) == 'ة' && strings.HasSuffix(hit, "h") &&
		ctx.hasNext && nextWordIsArticle(ctx.nextWord) {
		return hit[:len(hit)-1] + "tu"
	}
	// Ezafe marked with hamza above final heh (جامهٴ jámih-'i).
	if strings.HasSuffix(word, "ٴ") {
		return hit + "-'i"
	}
	// Persian ezafe after final áy: خدای مهربان Khudáy-i mihrabán;
	// after final í the ezafe is -yi (saḥargáhí-yi fuqará), but
	// only for curated construct nouns, not every í-final word.
	if mark == "" && ctx.lang == Persian && ctx.hasNext &&
		(strings.HasSuffix(hit, "áy") || strings.HasSuffix(hit, "iy")) &&
		!isFunctionWord(ctx.nextWord) {
		return hit + "-i"
	}
	if mark == "" && ctx.lang == Persian && ctx.hasNext &&
		stripTashkeel(word) == "سحرگاهی" && strings.HasSuffix(hit, "í") &&
		!isFunctionWord(ctx.nextWord) {
		return hit + "-yi"
	}
	if mark == "" {
		if ctx.sentenceFinal {
			// Pausal: drop a dictionary case vowel (al-ḥíni -> al-ḥín,
			// ash-shukru -> ash-shukr) and tanwín spelled with alif
			// (karíman -> karím, maqṣúdan -> maqṣúd).
			if lastLetter(word) == 'ا' && strings.HasSuffix(hit, "an") {
				return strings.TrimSuffix(hit, "an")
			}
			if lastLetter(word) == 'ة' && (strings.HasSuffix(hit, "ti") ||
				strings.HasSuffix(hit, "tu") || strings.HasSuffix(hit, "ta")) {
				return hit[:len(hit)-2] + "h"
			}
			// Pausal drop of a dictionary case vowel only for article
			// nouns (al-ḥíni -> al-ḥín, ash-shukru -> ash-shukr);
			// pronoun/genitive endings stay (wa-bi'l-ismi, ismuka).
			if (strings.HasSuffix(hit, "u") || strings.HasSuffix(hit, "i")) &&
				isArticleForm(hit) {
				return hit[:len(hit)-1]
			}
		}
		return hit
	}
	if ctx.lang == Persian && mark == "i" && lastLetter(word) != 'ة' &&
		!isVerbWord(ctx.nextWord) {
		// Ezafe written with kasra.
		if strings.HasSuffix(hit, "-i") || strings.HasSuffix(hit, "ih") {
			return hit
		}
		return hit + "-i"
	}
	if ctx.sentenceFinal {
		if lastLetter(word) == 'ة' && strings.HasSuffix(hit, "t"+mark) {
			return hit[:len(hit)-len(mark)-1] + "h"
		}
		// Pausal drop: u/i/tanwín always, a only for article nouns
		// (al-ʻÁlamína -> al-ʻÁlamín, but innaka/ashkuruka keep -ka).
		if strings.HasSuffix(hit, mark) && (mark != "a" || isArticleForm(hit)) {
			return hit[:len(hit)-len(mark)]
		}
		return hit
	}
	if len(mark) == 2 { // tanwín
		if lastLetter(word) == 'ة' && strings.HasSuffix(hit, "h") {
			return hit[:len(hit)-1] + "t" + mark
		}
		if strings.HasSuffix(hit, mark) {
			return hit
		}
		return hit + mark
	}
	// Short vowel mark.
	if strings.HasSuffix(hit, mark) ||
		(mark == "a" && strings.HasSuffix(hit, "á")) ||
		(mark == "i" && strings.HasSuffix(hit, "í")) ||
		(mark == "u" && strings.HasSuffix(hit, "ú")) {
		return hit
	}
	if lastLetter(word) == 'ة' && strings.HasSuffix(hit, "h") {
		return hit[:len(hit)-1] + "t" + mark
	}
	return hit + mark
}

// transliterateZWNJ handles Persian ZWNJ compounds: می‌طلبم mí-ṭalabam,
// به‌بحر bih-baḥr, بوده‌ای búdih-í, روزی‌است rúzí-st.
func (t *Transliterator) transliterateZWNJ(word string, ctx wordContext) string {
	parts := strings.Split(word, "‌")
	out := make([]string, 0, len(parts))
	for i, part := range parts {
		if part == "" {
			continue
		}
		partCtx := ctx
		partCtx.hasNext = i < len(parts)-1 || ctx.hasNext
		partCtx.sentenceFinal = ctx.sentenceFinal && i == len(parts)-1
		var res string
		switch {
		case ctx.lang == Persian && part == "می":
			res = "mí"
		case ctx.lang == Persian && part == "نمی":
			res = "namí"
		case ctx.lang == Persian && part == "به":
			res = "bih"
		case ctx.lang == Persian && part == "بی":
			res = "bí"
		case ctx.lang == Persian && part == "است" && i > 0:
			res = "st"
		case ctx.lang == Persian && part == "ای" && i > 0:
			res = "í"
		case ctx.lang == Persian && part == "ها":
			res = "há"
		default:
			res = t.transliterateWord(part, partCtx)
		}
		out = append(out, res)
	}
	return strings.Join(out, "-")
}

// prefixSplit splits Arabic proclitics و ب ل ف (wa-/bi-/li-/fa-) and ك
// before the article, when the remainder is a known/dictionary/article
// word: والله wa'lláh, لعرفانك li-ʻirfánika, ببحر bi-baḥri,
// وبالاسم wa-bi'l-ismi. Persian به/بی/می compounds use ZWNJ instead, so
// in Persian only و before an Arabic article/known word splits.
func (t *Transliterator) prefixSplit(word string, ctx wordContext) (string, bool) {
	letters := []rune(stripTashkeel(word))
	if len(letters) < 3 {
		return "", false
	}
	// لله / للحق / للعالمين: li- + article, spelled with one alif less.
	if letters[0] == 'ل' && letters[1] == 'ل' && len(letters) >= 4 &&
		ctx.lang == Arabic {
		articleWord := "ال" + string(letters[2:])
		restRes := t.transliterateWord(articleWord, ctx)
		if isArticleForm(restRes) {
			if !endsInVowel(restRes) {
				restRes += "i"
			}
			return "li'" + restRes[1:], true
		}
	}
	// Split off the first letter with its marks.
	runes := []rune(word)
	cut := 1
	for cut < len(runes) && isTashkeel(runes[cut]) {
		cut++
	}
	prefix, rest := runes[0], string(runes[cut:])
	restLetters := []rune(stripTashkeel(rest))
	if len(restLetters) < 2 {
		return "", false
	}
	var pre string
	switch prefix {
	case 'و':
		pre = "wa"
	case 'ب':
		pre = "bi"
	case 'ل':
		pre = "li"
	case 'ف':
		pre = "fa"
	case 'ك', 'ک':
		pre = "ka"
	default:
		return "", false
	}
	if ctx.lang == Persian && prefix != 'و' {
		return "", false
	}
	restIsArticle := len(restLetters) >= 3 && restLetters[0] == 'ا' && restLetters[1] == 'ل'
	restIsAllah := normalizeKnownKey(rest) == "الله"
	if pre == "ka" && !restIsArticle && !restIsAllah {
		return "", false
	}
	if ctx.lang == Persian && !restIsArticle && !restIsAllah &&
		normalizeKnownKey(rest) != "لک" && normalizeKnownKey(rest) != "فی" &&
		normalizeKnownKey(rest) != "في" {
		return "", false
	}
	accepted := restIsArticle || restIsAllah || t.knownOrDict(rest, ctx.lang)
	if !accepted && len(restLetters) >= 3 && prefix != 'ف' {
		// Vocalization-dictionary remainder (لعرفانك, ولك) or a vocalized
		// remainder (بألحانِ).
		if _, ok := t.vowelDict[normalizeVowelKey(rest)]; ok {
			accepted = true
		} else if hasVowelMark(rest) && ctx.lang == Arabic {
			accepted = true
		}
	}
	// Double prefix: و + ب/ل/ف + remainder.
	if !accepted && prefix == 'و' && len(restLetters) >= 3 {
		if _, ok := t.prefixSplit(rest, ctx); ok {
			accepted = true
		}
	}
	if !accepted {
		return "", false
	}
	restRes := t.transliterateWord(rest, ctx)
	if isArticleForm(restRes) {
		// Genitive after bi-/li-: bi'l-ismi, li'l-ḥaqqi.
		if (pre == "bi" || pre == "li") && !restIsAllah && !endsInVowel(restRes) {
			restRes += "i"
		}
		return pre + "'" + restRes[1:], true
	}
	return pre + "-" + restRes, true
}

func hasVowelMark(s string) bool {
	return strings.ContainsAny(s, "ًٌٍَُِٰ")
}

var sunLetters = map[rune]string{
	'ت': "t", 'ث': "th", 'د': "d", 'ذ': "dh", 'ر': "r", 'ز': "z",
	'س': "s", 'ش': "sh", 'ص': "ṣ", 'ض': "ḍ", 'ط': "ṭ", 'ظ': "ẓ",
	'ن': "n", 'ل': "l",
}

// articleSplit handles the definite article ال with sun-letter
// assimilation: الرحمن ar-Raḥmán, الشمس ash-shams, الحمد al-ḥamd,
// الأسماء al-Asmá'.
func (t *Transliterator) articleSplit(word string, ctx wordContext) (string, bool) {
	letters := []rune(stripTashkeel(word))
	if len(letters) < 4 || letters[0] != 'ا' || letters[1] != 'ل' {
		return "", false
	}
	// Remainder after ا ل and any marks on them.
	runes := []rune(word)
	idx, seen := 0, 0
	for idx < len(runes) && seen < 2 {
		if !isTashkeel(runes[idx]) {
			seen++
		}
		idx++
	}
	for idx < len(runes) && isTashkeel(runes[idx]) {
		idx++
	}
	rest := string(runes[idx:])
	restLetters := []rune(stripTashkeel(rest))
	if len(restLetters) < 2 {
		return "", false
	}
	restRes := t.transliterateWord(rest, ctx)
	if sun, ok := sunLetters[restLetters[0]]; ok && restLetters[0] != 'ل' {
		// Deduplicate a shadda-doubled initial (ar-rraḥmán -> ar-raḥmán).
		if strings.HasPrefix(restRes, sun+sun) {
			restRes = restRes[len(sun):]
		}
		return "a" + sun + "-" + restRes, true
	}
	return "al-" + restRes, true
}

// internalArticleCompound splits a word written without a space between
// two article words: المقتدرالقدير al-Muqtadiru'l-Qadír.
func (t *Transliterator) internalArticleCompound(word string, ctx wordContext) (string, bool) {
	letters := []rune(stripTashkeel(word))
	if len(letters) < 8 || letters[0] != 'ا' || letters[1] != 'ل' {
		return "", false
	}
	for i := 3; i+3 < len(letters); i++ {
		if letters[i] != 'ا' || letters[i+1] != 'ل' {
			continue
		}
		prev := letters[i-1]
		if prev == 'ا' || prev == 'و' || prev == 'ی' || prev == 'ي' {
			continue
		}
		left := string(letters[:i])
		right := string(letters[i:])
		if !t.knownOrDict(left, ctx.lang) || !t.knownOrDict(right, ctx.lang) {
			continue
		}
		leftRes := t.transliterateWord(left, ctx)
		rightRes := t.transliterateWord(right, ctx)
		if endsInVowel(leftRes) {
			return leftRes + "'" + rightRes[1:], true
		}
		return leftRes + "u'" + rightRes[1:], true
	}
	return "", false
}

// vowelDictLookup uses the 2000-entry vocalization dictionary. The stored
// form's final case vowel/tanwín is dropped (it reflects one occurrence's
// grammar), except before a following article/Alláh where liaison needs it
// (بسم bismi + الله -> Bismi'lláh, جميع jamíʻi + الأحوال -> jamíʻi'l-aḥwál).
func (t *Transliterator) vowelDictLookup(word string, ctx wordContext) (string, bool) {
	if hasVowelMark(word) {
		return "", false
	}
	vocalized, ok := t.vowelDict[normalizeVowelKey(word)]
	if !ok {
		return "", false
	}
	sub := ctx
	sub.fromVowelDict = true
	res := t.transliterateWord(vocalized, sub)
	nextIsArticle := false
	if ctx.hasNext {
		nl := []rune(stripTashkeel(ctx.nextWord))
		nextIsArticle = len(nl) >= 2 && nl[0] == 'ا' && nl[1] == 'ل'
	}
	if !nextIsArticle {
		res = stripFinalCase(res)
	}
	return res, true
}

func stripFinalCase(s string) string {
	for _, suf := range []string{"an", "in", "un"} {
		if strings.HasSuffix(s, suf) && len(s) > len(suf)+1 {
			return s[:len(s)-len(suf)]
		}
	}
	if strings.HasSuffix(s, "a") || strings.HasSuffix(s, "i") || strings.HasSuffix(s, "u") {
		return s[:len(s)-1]
	}
	return s
}

// suffixSplit handles pronoun/plural suffixes when the stem is known:
// كلمتك kalimatika, قلوبهم qulúbuhum, غافلان gháfilán, کنیزانت kanízánat.
func (t *Transliterator) suffixSplit(word string, ctx wordContext) (string, bool) {
	letters := []rune(stripTashkeel(word))
	type suffix struct {
		ar   string
		join string // appended after a stem ending in a vowel
		bare string // appended after a stem ending in a consonant
	}
	var suffixes []suffix
	if ctx.lang == Persian {
		suffixes = []suffix{
			{"تان", "tán", "atán"}, {"شان", "shán", "ashán"}, {"مان", "mán", "amán"},
			{"ها", "há", "há"}, {"ان", "án", "án"}, {"ات", "át", "át"},
			{"ت", "t", "at"}, {"ش", "sh", "ash"}, {"م", "m", "am"},
		}
	} else {
		suffixes = []suffix{
			{"هما", "humá", "uhumá"}, {"هم", "hum", "uhum"}, {"هن", "hunna", "uhunna"},
			{"كم", "kum", "ukum"}, {"كن", "kunna", "ukunna"}, {"ها", "há", "uhá"},
			{"نا", "ná", "uná"}, {"ني", "ní", "aní"}, {"نی", "ní", "aní"},
			{"ك", "ka", "uka"}, {"ک", "ka", "uka"}, {"ه", "hu", "uhu"},
			{"ي", "í", "í"}, {"ی", "í", "í"},
		}
	}
	for _, suf := range suffixes {
		sufLetters := []rune(suf.ar)
		if len(letters) <= len(sufLetters)+1 {
			continue
		}
		if string(letters[len(letters)-len(sufLetters):]) != suf.ar {
			continue
		}
		stem := string(letters[:len(letters)-len(sufLetters)])
		var stemRes string
		var ok bool
		if ctx.lang == Persian && len(sufLetters) == 1 {
			// کنم kunam, not kunnam: single-letter possessives need a
			// dictionary stem, not a vocalization-dictionary guess.
			stemRes, ok = t.lookupWord(stem, ctx.lang)
		} else {
			stemRes, ok = t.stemTransliteration(stem, ctx)
		}
		if !ok {
			continue
		}
		if endsInVowel(stemRes) {
			return stemRes + suf.join, true
		}
		return stemRes + suf.bare, true
	}
	return "", false
}

// stemTransliteration transliterates a suffix stem, preferring the
// vocalization dictionary's form with its final vowel kept
// (كلمة kalimati + ka, اسم ismu + ka, عباد ʻibáda + ka).
func (t *Transliterator) stemTransliteration(stem string, ctx wordContext) (string, bool) {
	if vocalized, ok := t.vowelDict[normalizeVowelKey(stem)]; ok {
		sub := ctx
		sub.fromVowelDict = true
		sub.sentenceFinal = false
		res := t.transliterateWord(vocalized, sub)
		// ة stem before a pronoun is t: أفئدة af'ida -> af'idatu + hum.
		if lastLetter(stem) == 'ة' && strings.HasSuffix(res, "h") {
			res = res[:len(res)-1] + "tu"
		}
		return res, true
	}
	if hit, ok := t.lookupWord(stem, ctx.lang); ok {
		if lastLetter(stem) == 'ة' && strings.HasSuffix(hit, "h") {
			hit = hit[:len(hit)-1] + "tu"
		}
		return hit, true
	}
	return "", false
}
