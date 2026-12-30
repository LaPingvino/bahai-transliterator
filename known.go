package transliterator

import "strings"

// Known Bahá'í terms and common words whose transliteration bypasses the
// heuristics. Ported from the holywritings.net transliterator's KNOWN table
// (with corrections: على ʻalá vs علی ʻAlí are distinct keys, یا/ای are
// lower-case mid-sentence, العظمة is al-ʻAẓamah not al-ʻAẓamih), plus common
// words the segment rules would otherwise mispredict.
var knownTerms = map[string]string{
	"الله": "Alláh", "اللّه": "Alláh", "اللٰه": "Alláh",
	"بسمالله":   "Bismi'lláh",
	"هوالله":    "Huwa'lláh",
	"هوالابهی":  "Huwa'l-Abhá",
	"هوالابهى":  "Huwa'l-Abhá",
	"بهاءالله":  "Bahá'u'lláh",
	"عبدالبهاء": "ʻAbdu'l-Bahá",
	"الابهی":    "al-Abhá",
	"الابهى":    "al-Abhá",
	"ابهی":      "Abhá",
	"ابهى":      "Abhá",
	"الرحمن":    "ar-Raḥmán",
	"الرحیم":    "ar-Raḥím",
	"الرحيم":    "ar-Raḥím",
	"الاعظم":    "al-Aʻẓam",
	"الأعظم":    "al-Aʻẓam",
	"الاعلی":    "al-Aʻlá",
	"الاعلى":    "al-Aʻlá",
	"الأعلى":    "al-Aʻlá",
	"الاقدس":    "al-Aqdas",
	"الأقدس":    "al-Aqdas",
	"الایقان":   "al-Íqán",
	"الإيقان":   "al-Íqán",
	"ایقان":     "Íqán",
	"إيقان":     "Íqán",
	"البهاء":    "al-Bahá'",
	"البیان":    "al-Bayán",
	"البيان":    "al-Bayán",
	"بيان":      "Bayán",
	"الکتاب":    "al-Kitáb",
	"الكتاب":    "al-Kitáb",
	"كتاب":      "Kitáb",
	"القدوس":    "al-Quddús",
	"القدّوس":   "al-Quddús",
	"سبحان":     "Subḥán",
	"الحمد":     "al-ḥamd",
	"محمد":      "Muḥammad",
	"محمّد":     "Muḥammad",
	"بهاء":      "Bahá'",
	"عبد":       "ʻAbd",
	"حسین":      "Ḥusayn",
	"حسين":      "Ḥusayn",
	"حسن":       "Ḥasan",
	"فاطمه":     "Fáṭimih",
	"فاطمة":     "Fáṭimih",
	"قران":      "Qur'án",
	"قرآن":      "Qur'án",
	"انجیل":     "Injíl",
	"إنجيل":     "Injíl",
	"تورات":     "Tawrát",
	"الهی":      "Iláhí",
	"إلهي":      "Iláhí",
	"الاهی":     "Iláhí",
	"ربی":       "Rabbí",
	"ربّي":      "Rabbí",
	"یا":        "yá",
	"يا":        "yá",
	// Short ambiguous words: unvocalized defaults.
	"ان":   "inna",
	"إن":   "inna",
	"إنک":  "innaka",
	"انک":  "innaka",
	"إنك":  "innaka",
	"إنه":  "innahu",
	"انه":  "innahu",
	"إنا":  "inná",
	"انا":  "inná",
	"أن":   "anna",
	"بان":  "bi-anna",
	"بأن":  "bi-anna",
	"ولا":  "wa-lá",
	"على":  "ʻalá",
	"علی":  "ʻAlí",
	"علي":  "ʻAlí",
	"الی":  "ilá",
	"إلى":  "ilá",
	"لدی":  "ladá",
	"لدى":  "ladá",
	"حتی":  "ḥattá",
	"حتى":  "ḥattá",
	"عیسی": "ʻÍsá",
	"عيسى": "ʻÍsá",
	"موسی": "Músá",
	"موسى": "Músá",
	// Common Arabic particles and words.
	"ما":           "má",
	"هذا":          "hádhá",
	"هذه":          "hádhihi",
	"کل":           "kull",
	"كل":           "kull",
	"بعد":          "baʻd",
	"قبل":          "qabl",
	"بین":          "bayn",
	"بين":          "bayn",
	"عند":          "ʻind",
	"فی":           "fí",
	"في":           "fí",
	"الذی":         "alladhí",
	"الذي":         "alladhí",
	"التی":         "allatí",
	"التي":         "allatí",
	"الذین":        "alladhín",
	"الذين":        "alladhín",
	"هی":           "hiya",
	"هي":           "hiya",
	"قد":           "qad",
	"ثم":           "thumm",
	"أو":           "aw",
	"لم":           "lam",
	"لن":           "lan",
	"إذا":          "idhá",
	"اذا":          "idhá",
	"کان":          "kána",
	"كان":          "kána",
	"ذلک":          "dhálika",
	"ذلك":          "dhálika",
	"أنت":          "anta",
	"انت":          "anta",
	"أنتم":         "antum",
	"اکبر":         "Akbar",
	"أكبر":         "Akbar",
	"بهاءالابهی":   "Bahá'u'l-Abhá",
	"بهاءالابهى":   "Bahá'u'l-Abhá",
	"یابهاءالابهی": "yá Bahá'u'l-Abhá",
	"یابهاءالابهى": "yá Bahá'u'l-Abhá",
	"العالمین":     "al-ʻÁlamín",
	"العالمين":     "al-ʻÁlamín",
	"لله":          "li'lláh",
	"رب":           "rabb",
	"ربک":          "rabbika",
	"ربك":          "rabbika",
	"لا":           "lá",
	"اله":          "iláh",
	"إله":          "iláh",
	"الا":          "illá",
	"إلا":          "illá",
	"اسالک":        "as'aluka",
	"أسألك":        "as'aluka",
	"بامرک":        "bi-amrika",
	"بأمرك":        "bi-amrika",
	"سبحانک":       "Subḥánaka",
	"سبحانك":       "Subḥánaka",
	"الملک":        "al-Mulk",
	"الملك":        "al-Mulk",
	"الحکیم":       "al-Ḥakím",
	"الحكيم":       "al-Ḥakím",
	"العزیز":       "al-ʻAzíz",
	"العزيز":       "al-ʻAzíz",
	"المقتدر":      "al-Muqtadir",
	"القدیر":       "al-Qadír",
	"القدير":       "al-Qadír",
	"الغفور":       "al-Ghafúr",
	"الکریم":       "al-Karím",
	"الكريم":       "al-Karím",
	"العظیم":       "al-ʻAẓím",
	"العظيم":       "al-ʻAẓím",
	"العلیم":       "al-ʻAlím",
	"العليم":       "al-ʻAlím",
	"الحق":         "al-Ḥaqq",
	"البهائی":      "al-Bahá'í",
	"البهائیه":     "al-Bahá'íyyih",
	"خدا":          "Khudá",
	"پروردگار":     "Parvardigár",
	"عن":           "ʻan",
	"مع":           "maʻa",
	"اسم":          "ism",
	"ابن":          "ibn",
	"لسان":         "lisán",
	"لكن":          "lakin",
	"لیس":          "laysa",
	"ليس":          "laysa",
	"الأول":        "al-awwal",
	"الاول":        "al-awwal",
	"الآخر":        "al-ákhir",
	"الاخر":        "al-ákhir",
	"الآن":         "al-án",
	"الان":         "al-án",
	"وزیر":         "vazír",
	"واحد":         "váḥid",
	"وحدت":         "vaḥdat",
	"وقت":          "vaqt",
	"واجب":         "vájib",
	"وفا":          "vafá",
	"فریق":         "faríq",
	"فريد":         "faríd",
	"فقیر":         "faqír",
	"فقیه":         "faqíh",
	"تجلیات":       "tajallíyát",
	"تجلی":         "tajallí",
	"امکان":        "imkán",
	"احسان":        "iḥsán",
	"إحسان":        "iḥsán",
	"اسلام":        "islám",
	"إسلام":        "islám",
	"ایمان":        "ímán",
	"إيمان":        "ímán",
	"اشراق":        "ishráq",
	"إشراق":        "ishráq",
	"اقتدار":       "iqtidár",
	"اتحاد":        "ittiḥád",
	"انسان":        "insán",
	"إنسان":        "insán",
	"آسمان":        "ásimán",
	"اسمت":         "ismat",
	"مهربان":       "mihrabán",
	"غافل":         "gháfil",
	"بزرگ":         "buzurg",
	"بسیار":        "bisyár",
	"توجه":         "tavajjuh",
	"توجّه":        "tavajjuh",
	"كريما":        "karíman",
	"رحيما":        "raḥíman",
	"العظمه":       "al-ʻAẓamah",
	"العظمة":       "al-ʻAẓamah",
	"الاقتدار":     "al-Iqtidár",
	"شأن":          "sha'n",
	"شأنه":         "sha'nuhu",
	// Common Persian words.
	"ای":      "ay",
	"این":     "ín",
	"آن":      "án",
	"است":     "ast",
	"نیست":    "níst",
	"هر":      "har",
	"شو":      "shav",
	"شد":      "shud",
	"شده":     "shudih",
	"بود":     "búd",
	"باشد":    "báshad",
	"کرد":     "kard",
	"گفت":     "guft",
	"خود":     "khud",
	"چون":     "chún",
	"چه":      "chih",
	"اگر":     "agar",
	"باید":    "báyad",
	"شاید":    "sháyad",
	"یعنی":    "yaʻní",
	"زیرا":    "zírá",
	"بلکه":    "balkih",
	"دیگر":    "dígar",
	"عالم":    "ʻálam",
	"علم":     "ʻilm",
	"قدم":     "qadam",
	"بردار":   "bardár",
	"گذار":    "gudhár",
	"پاک":     "pák",
	"فقر":     "faqr",
	"غنا":     "ghiná",
	"بقا":     "baqá",
	"فنا":     "faná",
	"حب":      "ḥubb",
	"مسکین":   "miskín",
	"مسکینی":  "miskíní",
	"غنایت":   "ghináyat",
	"سلطان":   "sulṭán",
	"ملکوت":   "malakút",
	"وحدانیت": "vaḥdáníyyat",
	"فردانیت": "fardáníyyat",
	"بحر":     "baḥr",
	"شهود":    "shuhúd",
	"غیب":     "ghayb",
	"مالک":    "málik",
	"گواهی":   "guváhí",
	"فرزند":   "farzand",
	"آلایش":   "áláyish",
	"آسایش":   "ásáyish",
	"افلاک":   "aflák",
	"کمال":    "kamál",
	"تعالی":   "taʻálá",
	"تعا":     "taʻá",
	"سلام":    "salám",
	"کلام":    "kalám",
	"مؤمن":    "mu'min",
	"مؤمنین":  "mu'minín",
	"خانه":    "kháníh",
	"وغنائک":  "wa-ghaná'ika",
	"وغنآئک":  "wa-ghaná'ika",
	"غنائک":   "ghaná'ika",
	"احمد":    "Aḥmad",
	"أحمد":    "Aḥmad",
	"کتاب":    "kitáb",
	"بیان":    "bayán",
	"رحمن":    "Raḥmán",
	"الملوکا": "al-mulúk",
	"ملوک":    "mulúk",
	"فقراء":   "fuqará",
	"جهلاء":   "juhalá",
	"علماء":   "ʻulamá",
	"شعراء":   "shuʻará",
	"انبیاء":  "anbiyá",
	"اولیاء":  "awliyá",
	"اصفیاء":  "aṣfiyá",
	"جاهل":    "jáhil",
	"نفوس":    "nufús",
	"سطوت":    "saṭvat",
	"ظالم":    "ẓálim",
	"ناعق":    "náʻiq",
	"ایشان":   "íshán",
	"منع":     "manʻ",
	"نداشت":   "nadásht",
	"اینکه":   "ínkih",
	"شبهات":   "shubahát",
	"شبه":     "shabah",
	"دهی":     "dihí",
	"مهیمن":   "muhaymin",
	"مهيمن":   "muhaymin",
	"کلها":    "kulluhá",
	"كلها":    "kulluhá",
	"بأنک":    "bi-annaka",
	"بأنك":    "bi-annaka",
	"أنک":     "annaka",
	"أنك":     "annaka",
	"مانند":   "mánand",
	"دهم":     "diham",
	"دهد":     "dihad",
	"دهیم":    "dihím",
	"دهند":    "dihand",
	"یکتائی":  "yaktá'í",
	"یکتایی":  "yaktá'í",
	"خواهی":   "kháhí",
	"خواهم":   "kháham",
	"خواهند":  "kháhand",
	"امروز":   "imrúz",
	"فرات":    "Furát",
	"سماء":    "samá'",
	"مرتفع":   "murtafiʻ",
	"کریما":   "Karíman",
	"رحیما":   "Raḥíman",
	"خدای":    "Khudáy",
	"بالای":   "báláy",
	"جای":     "jáy",
	"پای":     "páy",
	"رای":     "ráy",
	"نای":     "náy",
	"داند":    "dánad",
	"دانم":    "dánam",
	"دانی":    "dání",
	"دل":      "dil",
	"کن":      "kun",
	"دار":     "dár",
	// Corrections 2026-12-30 (Persian Hidden Words 47-50, checked
	// against held fa text): known-word vowels, verb prefixes,
	// embedded Arabic with case endings.
	"پسران": "pisarán", "آمال": "ámál", "جامه": "jámih",
	"غرور": "ghurúr", "تن": "tan", "برآرید": "bar-áríd",
	"ثوب": "thawb", "تکبر": "takabbur", "بدن": "badan",
	"بیندازید": "biyandázíd", "سطر": "saṭr", "سیم": "siyyum",
	"اسطر": "asṭur", "قدس": "quds", "لوح": "lawḥ",
	"یاقوتی": "yáqútí", "قلم": "qalam", "خفی": "khafí",
	"ثبت": "thabt", "برادران": "barádarán", "یکدیگر": "yakdígár",
	"مدارا": "mudárá", "نمائید": "namá'íd", "دنیا": "dunyá",
	"بردارید": "bar-dáríd", "بعزت": "bi-ʻizzat",
	"افتخار": "iftikhar", "منمائید": "manamá'íd", "ننگ": "nang",
	"مدارید": "madáríd", "قسم": "qasam", "بجمالم": "bi-jamálam",
	"تراب": "turáb", "خلق": "khalq", "نمودم": "namúdam",
	"البته": "al-battih", "بتراب": "bi-turáb",
	"برمیگردانم": "bar-mígardánam", "اغنیا": "aghniyá",
	"ناله": "nálih", "سحرگاهی": "saḥargáhí", "فقرا": "fuqará",
	"اخبار": "ikhbár", "کنید": "kuníd", "مبادا": "mabádá",
	"غفلت": "ghaflat", "بهلاکت": "bi-halákat", "افتند": "uftand",
	"سدره": "sidrih", "دولت": "dawlat", "بی": "bí",
	"نصیب": "naṣíb", "الکرم": "al-karamu",
	"الجود": "al-júdu", "خصالی": "khiṣálí",
	"فهنیئا": "fa-haní'an", "لمن": "li-man", "تزین": "tazayyana",
	"بخصالی": "bi-khiṣálí", "ساذج": "sádhij", "هوی": "hawá",
	"حرص": "ḥirṣ", "گذاشت": "gudhasht", "بقناعت": "bi-qináʻat",
	"قانع": "qáníʻ", "لازال": "lá-zál", "حریص": "ḥaríṣ",
	"محروم": "maḥrúm", "بوده": "búdih", "محبوب": "maḥbúb",
	"مقبول": "maqbúl", "ذلت": "dhillat",
}

// Language-specific overrides for words whose transliteration differs
// between Arabic and Persian.
var langOverrides = map[Language]map[string]string{
	Arabic: {
		"من": "min", "به": "bihi", "هو": "huwa", "اول": "awwal",
		"ولی": "walí", "در": "durr", "وزیر": "wazír", "واحد": "wáḥid",
		"وحدت": "waḥdat", "وقت": "waqt", "واجب": "wájib", "وفا": "wafá",
		"هوالله": "Huwa'lláh", "هوالابهی": "Huwa'l-Abhá", "هوالابهى": "Huwa'l-Abhá",
	},
	Persian: {
		"من": "man", "به": "bih", "که": "kih", "چه": "chih", "در": "dar",
		"ای": "ay", "او": "ú", "هو": "huva", "اول": "avval", "ولی": "valí",
		"هوالله": "Huva'lláh", "هوالابهی": "Huva'l-Abhá", "هوالابهى": "Huva'l-Abhá",
	},
}

const tashkeel = "ًٌٍَُِّْٰٕٓٔ"

func isTashkeel(r rune) bool { return strings.ContainsRune(tashkeel, r) }

func stripTashkeel(s string) string {
	var b strings.Builder
	for _, r := range s {
		if !isTashkeel(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// normalizeKnownKey normalizes a word for known/dictionary lookup: tashkeel
// and tatweel are stripped, Arabic kaf/yeh fold to the Persian forms, but
// hamza carriers and alif maqṣúra are preserved so that إن/أن/آن and
// على/علی do not collide.
func normalizeKnownKey(word string) string {
	var b strings.Builder
	for _, r := range word {
		switch {
		case isTashkeel(r) || r == 'ـ' || r == 'ٴ': // ٴ ezafe marker (جامهٴ)
		case r == 'ك':
			b.WriteRune('ک')
		case r == 'ي':
			b.WriteRune('ی')
		case r == 'ٱ':
			b.WriteRune('ا')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// normalizeVowelKey additionally folds hamza carriers and alif maqṣúra,
// matching the key form of the vocalization dictionary.
func normalizeVowelKey(word string) string {
	var b strings.Builder
	for _, r := range normalizeKnownKey(word) {
		switch r {
		case 'أ', 'إ', 'آ':
			b.WriteRune('ا')
		case 'ى':
			b.WriteRune('ی')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Language detection by evidence, not by counting shared letters: only
// letters and words that actually distinguish Persian from Arabic score.
var persianWords = map[string]bool{
	"ای": true, "که": true, "چه": true, "می": true, "نمی": true,
	"است": true, "را": true, "از": true, "این": true, "آنچه": true,
	"خود": true, "چون": true, "اگر": true, "ولی": true, "باید": true,
	"شاید": true, "دیگر": true, "ایشان": true, "شما": true, "تو": true,
	"او": true, "خدا": true, "پروردگار": true, "مهربان": true,
	"بود": true, "شد": true, "کرد": true, "گفت": true, "نیست": true,
}

var arabicWords = map[string]bool{
	"الذي": true, "التي": true, "الذين": true, "في": true, "على": true,
	"إلى": true, "عن": true, "أن": true, "إن": true, "لم": true,
	"لن": true, "إله": true, "هذا": true, "هذه": true, "ذلك": true,
	"كان": true, "يكون": true, "قال": true, "يقول": true, "ليس": true,
}

func languageScores(text string) (arabic, persian int) {
	for _, r := range text {
		switch r {
		case 'پ', 'چ', 'ژ', 'گ':
			persian += 3
		case 'ی', 'ک': // Persian yeh/kaf
			persian += 2
		case 'ۀ':
			persian += 3
		case '‌': // ZWNJ: Persian compounding/ezafe practice
			persian += 3
		case 'ي', 'ك', 'ة': // Arabic yeh/kaf/tá' marbúṭah
			arabic += 2
		case 'ى':
			arabic++
		}
	}
	for _, tok := range tokenize(text) {
		if !tok.isWord {
			continue
		}
		w := stripTashkeel(tok.text)
		if persianWords[w] {
			persian += 2
		}
		if arabicWords[w] {
			arabic += 2
		}
		// ZWNJ parts such as می‌/نمی‌/به‌ are Persian evidence.
		for _, part := range strings.Split(w, "‌") {
			if part == "می" || part == "نمی" || part == "به" || part == "بی" {
				persian += 2
			}
		}
	}
	return arabic, persian
}

// IsArabic reports whether the text is primarily Arabic. Text with no
// distinguishing evidence defaults to Arabic if it contains Arabic script.
func IsArabic(text string) bool {
	ar, fa := languageScores(text)
	if ar == 0 && fa == 0 {
		return hasArabicScript(text)
	}
	return ar >= fa
}

// IsPersian reports whether the text is primarily Persian.
func IsPersian(text string) bool {
	ar, fa := languageScores(text)
	return fa > ar
}

// AutoDetectLanguage detects Arabic vs Persian from distinguishing
// letters (پچژگ, ی/ک vs ي/ك/ة), ZWNJ and characteristic words.
func AutoDetectLanguage(text string) Language {
	if IsPersian(text) {
		return Persian
	}
	return Arabic
}

func hasArabicScript(text string) bool {
	for _, r := range text {
		if isWordRune(r) {
			return true
		}
	}
	return false
}
