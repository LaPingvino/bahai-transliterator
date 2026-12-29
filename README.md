# bahai-transliterator

Arabic and Persian transliteration into the Latin orthography used in
Bahá'í publications: á/í/ú for long vowels, ḥ ṣ ḍ ṭ ẓ for the emphatics,
ʻ (U+02BB) for ʻayn, and ' for hamza.

## Usage

```go
package main

import (
	"fmt"

	transliterator "github.com/LaPingvino/bahai-transliterator"
)

func main() {
	tr, err := transliterator.New()
	if err != nil {
		panic(err)
	}
	fmt.Println(tr.Transliterate("بسم الله الرحمن الرحيم", transliterator.Arabic))
	// Bismi'lláh ar-Raḥmán ar-Raḥím
	fmt.Println(tr.Transliterate("ای خدای مهربان", transliterator.Persian))
	// Ay Khudáy-i mihrabán

	lang := transliterator.AutoDetectLanguage("پروردگار چه کنم") // Persian
	fmt.Println(tr.Transliterate("پروردگار چه کنم", lang))
}
```

`New` loads the dictionaries from data embedded in the package
(`go:embed`), so it works from any working directory.

A small command-line front end is in `cmd/`:

```sh
go run ./cmd -lang auto < prayer.txt
```

## How it works

Dictionary-first, in this order:

1. Language-specific overrides (من is `min` in Arabic, `man` in Persian;
   به is `bihi`/`bih`; هو is `huwa`/`huva`) and the embedded common-word
   dictionaries (`data/arabic_dictionary.json`,
   `data/persian_dictionary.json`).
2. A curated known-terms table (الله Alláh, إلهي Iláhí, على ʻalá vs
   علی ʻAlí, لا lá, إلا illá, …), ported from the holywritings.net
   transliterator.
3. Morphology: proclitic prefixes (والله wa'lláh, لعرفانك li-ʻirfánika,
   ببحر bi-baḥri, وبالاسم wa-bi'l-ismi), the definite article with
   sun-letter assimilation (الرحمن ar-Raḥmán, الشمس ash-shams,
   الحمد al-ḥamd), and pronoun/plural suffixes (كلمتك kalimatika,
   قلوبهم qulúbuhum, غافلان gháfilán).
4. A 2000-entry vocalization dictionary (`data/ar_vowels.json`, from
   holywritings.net) for unvocalized words, with its stored final case
   vowel/tanwín dropped except where liaison needs it.
5. Segment transliteration with context rules for the carrier letters
   ا و ی (alif after a consonant is á; و is w/v/ú/aw by context; ی is
   y/í/ay, and y after á), shadda doubling, hamza carriers ئ/ؤ
   (سائل sá'il, مؤمن mu'min), ة pausal h vs construct t
   (رحمة raḥmah, رحمة الله raḥmatu'lláh), Persian final silent ه
   (خانه kháníh, کرده kardih), ezafe written with kasra, ی or ۀ
   (کنیزِ kaníz-i, خدای مهربان Khudáy-i mihrabán, نملۀ namliy-i), and
   ZWNJ compounds (می‌طلبم mí-ṭalabam, به‌بحر bih-baḥr, بوده‌ای búdih-í).
   Unvocalized consonant clusters get predicted vowels from bigram
   statistics (`data/ar_bigrams.json`).

Cross-word liaison (waṣl) joins a vowel-final word to a following
definite article or Alláh: أنت المهيمن anta'l-Muhayminu, في الدنيا
fí'd-dunyá, لا إله إلا الله lá iláha illá'lláh. Sentence-final words are
pausal: final short case vowels and tanwín drop (الحكيمُ al-Ḥakím,
كريمٍ karím). Punctuation, spacing and line breaks are preserved;
Arabic punctuation ،؛؟ maps to ,;? and Arabic-Indic digits to 0-9.
Sentences and headings are capitalized.

`AutoDetectLanguage` scores only distinguishing evidence: Persian
پچژگ, ی/ک, ۀ and ZWNJ against Arabic ي/ك/ة, plus characteristic words —
shared letters do not vote.

## Limits

- Unvocalized vowel prediction is heuristic. Arabic and Persian script
  omits most short vowels, so an unknown unvocalized word can get a wrong
  predicted vowel (or a wrong reading of an ambiguous spelling). The
  dictionaries cover common religious vocabulary; beyond that, treat the
  output as a reading aid, not a scholarly edition.
- Capitalization of divine names and titles is lexical; unknown names
  after the article stay lower-case (al-mukhliṣín), known ones are
  capitalized (al-Muhaymin, ar-Raḥmán).
- Construct-state and case endings follow the marks when present and
  common patterns when absent; unmarked genitive constructs other than
  ة + article are not inferred.
- Persian short vowels follow Bahá'í convention (i for e, u for o:
  bih, kih, khud, guft), not modern Iranian romanization.

## Tests

```sh
go vet ./...
go test ./...
```

The test suite scores the transliteration of ten published prayer
passages (Arabic and Persian) against their published transliterations,
plus unit tests for the rules above. Similarity is a rune-level
Levenshtein percentage; note some published expectations contain their
own errors (macrons ā ī ū, tubashshshiru, shahádaat), so 100% is not
the goal.

## Licence

No licence file exists in the original repository, and none has been
invented here. Choosing a licence is the repository owner's call; until
then, all rights are reserved by default.
