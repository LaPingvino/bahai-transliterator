package transliterator

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// similarity is a rune-level Levenshtein similarity in percent.
// (The original returned a 0-1 fraction that was compared against
// percentage targets, so every prayer test reported ~0%.)
func similarity(expected, actual string) float64 {
	a := []rune(strings.ToLower(expected))
	b := []rune(strings.ToLower(actual))
	if len(a) == 0 && len(b) == 0 {
		return 100
	}
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min3(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	longer := len(a)
	if len(b) > longer {
		longer = len(b)
	}
	return 100 * (1 - float64(prev[len(b)])/float64(longer))
}

func min3(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}

func mustNew(t *testing.T) *Transliterator {
	t.Helper()
	tr, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return tr
}

// TestPrayerPassages scores the ten published prayer passages. Before the
// correction these scored 71.6-92.6% (average 80.8%) by this metric, and
// 0/10 reached the old suite's (broken) 50% target.
func TestPrayerPassages(t *testing.T) {
	tr := mustNew(t)
	total := 0.0
	for _, tc := range prayerCases {
		t.Run(tc.name, func(t *testing.T) {
			got := tr.Transliterate(tc.input, tc.lang)
			score := similarity(tc.expected, got)
			total += score
			t.Logf("score %.1f%% (target %.0f%%)", score, tc.target)
			if score < tc.target {
				t.Errorf("score %.1f%% below target %.0f%%\nExpected: %s\nGot:      %s",
					score, tc.target, tc.expected, got)
			}
		})
	}
	t.Logf("average %.1f%% over %d passages", total/float64(len(prayerCases)), len(prayerCases))
}

type jsonTestData struct {
	TestCases []struct {
		Name     string  `json:"name"`
		Input    string  `json:"input"`
		Expected string  `json:"expected"`
		MinScore float64 `json:"min_score"`
	} `json:"test_cases"`
}

func TestJSONTestCases(t *testing.T) {
	tr := mustNew(t)
	for _, tc := range []struct {
		file string
		lang Language
	}{
		{"test_cases/arabic_test_cases.json", Arabic},
		{"test_cases/persian_test_cases.json", Persian},
	} {
		data, err := os.ReadFile(tc.file)
		if err != nil {
			t.Fatalf("read %s: %v", tc.file, err)
		}
		var td jsonTestData
		if err := json.Unmarshal(data, &td); err != nil {
			t.Fatalf("parse %s: %v", tc.file, err)
		}
		for _, c := range td.TestCases {
			got := tr.Transliterate(c.Input, tc.lang)
			score := similarity(c.Expected, got)
			t.Logf("%s %s: %.1f%% (min %.0f%%)", tc.lang, c.Name, score, c.MinScore)
			if score < c.MinScore {
				t.Errorf("%s %s: score %.1f%% below min %.0f%%\nExpected: %s\nGot:      %s",
					tc.lang, c.Name, score, c.MinScore, c.Expected, got)
			}
		}
	}
}

func TestCommonPatterns(t *testing.T) {
	tr := mustNew(t)
	tests := []struct {
		name, input, expected string
		lang                  Language
	}{
		{"Allah", "الله", "Alláh", Arabic},
		{"wa-Allah liaison", "والله", "Wa'lláh", Arabic},
		{"shahada formula", "لا إله إلا الله", "Lá iláha illá'lláh", Arabic},
		{"basmala", "بسم الله الرحمن الرحيم", "Bismi'lláh ar-Raḥmán ar-Raḥím", Arabic},
		{"short obligatory opening", "أشهد يا إلهي بأنّك خلقتني لعرفانك وعبادتك",
			"Ashhadu yá Iláhí bi-annaka khalaqtaní li-ʻirfánika wa-ʻibádatika", Arabic},
		{"Persian God", "خدا", "Khudá", Persian},
		{"Persian Lord", "پروردگار", "Parvardigár", Persian},
		{"Persian vocative ezafe", "ای خدای مهربان", "Ay Khudáy-i mihrabán", Persian},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tr.Transliterate(tc.input, tc.lang); got != tc.expected {
				t.Errorf("input %s: expected %q, got %q", tc.input, tc.expected, got)
			}
		})
	}
}

func TestRules(t *testing.T) {
	tr := mustNew(t)
	tests := []struct {
		name, input, expected string
		lang                  Language
	}{
		// Article: moon, sun assimilation, liaison.
		{"moon article", "الحمد", "Al-ḥamd", Arabic},
		{"sun article", "الشمس", "Ash-shams", Arabic},
		{"article liaison", "في الدنيا", "Fí'd-dunyá", Arabic},
		{"prefix article", "فِي الدُّنْيا وَالآخِرَةِ وَإِنَّكَ", "Fí'd-dunyá wa'l-ákhirati wa-innaka", Arabic},
		{"double prefix", "وبالاسم", "Wa-bi'l-ismi", Arabic},
		{"prefix known", "ببحر", "Bi-baḥri", Arabic},
		// Shadda, long vowels, hamza carriers, ʻayn.
		{"shadda", "إنّ الله", "Inna'lláh", Arabic},
		{"alif after consonant", "سلام", "Salám", Arabic},
		{"waw long", "نور", "Núr", Arabic},
		{"ya long", "كريم", "Karím", Arabic},
		{"ya after á", "خدای", "Khudáy", Persian},
		{"hamza carrier ya", "سائل", "Sá'il", Arabic},
		{"hamza carrier waw", "مؤمن", "Mu'min", Arabic},
		{"ayn", "على", "ʻAlá", Arabic},
		{"ali name", "علی", "ʻAlí", Persian},
		{"ilahi not ilhi", "إلهي", "Iláhí", Arabic},
		// ة pausal vs construct, tanwín pausal.
		{"ta marbuta pausal", "رحمة", "Raḥmah", Arabic},
		{"ta marbuta construct", "رحمة الله", "Raḥmatu'lláh", Arabic},
		{"tanwin medial", "قُدْسٍ مَلِيحٍ", "Qudsin malíḥ", Arabic},
		// Persian: ezafe, ZWNJ, silent heh, bih/kih.
		{"ezafe kasra", "كنيزِ من", "Kaníz-i man", Persian},
		{"ezafe heh hamza", "نملۀ فانيه", "Namliy-i fáníh", Persian},
		{"zwnj mi", "مي‌طلبم", "Mí-ṭalabam", Persian},
		{"zwnj bih", "به‌بحر", "Bih-baḥr", Persian},
		{"zwnj ast", "روزي‌است", "Rúzí-st", Persian},
		{"silent heh", "خانه", "Kháníh", Persian},
		{"bih kih chih", "به كه چه", "Bih kih chih", Persian},
		{"persian va", "خدا و پروردگار", "Khudá va Parvardigár", Persian},
		// Punctuation and digits preserved/mapped.
		{"punctuation", "إِلهِي، أَشْكُرُكَ. كيف؟", "Iláhí, ashkuruka. Kayf?", Arabic},
		{"digits", "سال ۲۰۲۶", "Sál 2026", Persian},
		{"latin passthrough", "hello الله world", "hello Alláh world", Arabic},
		// Persian Hidden Words 47-50 (2026-12-30, checked against held fa).
		{"HW47 vocative", "ای پسران آمال", "Ay pisarán-i ámál", Persian},
		{"HW47 ezafe marker", "جامهٴ غرور را از تن برآرید و ثوب تکبّر از بدن بیندازید", "Jámih-'i ghurúr rá az tan bar-áríd va thawb-i takabbur az badan biyandázíd", Persian},
		{"HW48 lines", "در سطر سیّم از اسطر قدس که در لوح یاقوتی از قلم خفیّ ثبت شده این است", "Dar saṭr-i siyyum az asṭur-i quds kih dar lawḥ-i yáqútí az qalam-i khafí thabt shudih ín ast", Persian},
		{"HW48 brethren", "با یکدیگر مدارا نمائید و از دنیا دل بردارید بعزّت افتخار منمائید و از ذلّت ننگ مدارید", "Bá yakdígár mudárá namá'íd va az dunyá dil bar-dáríd bi-ʻizzat iftikhar manamá'íd va az dhillat nang madáríd", Persian},
		{"HW48 dust", "قسم بجمالم که کل را از تراب خلق نمودم و البتّه بتراب برمیگردانم", "Qasam bi-jamálam kih kull rá az turáb khalq namúdam va'l-battih bi-turáb bar-mígardánam", Persian},
		{"HW49 rich", "اغنیا را از نالهٴ سحرگاهی فقرا اخبار کنید که مبادا از غفلت بهلاکت افتند و از سدرهٴ دولت بی نصیب مانند", "Aghniyá rá az nálih-'i saḥargáhí-yi fuqará ikhbár kuníd kih mabádá az ghaflat bi-halákat uftand va az sidrih-'i dawlat bí naṣíb mánand", Persian},
		{"HW49 arabic", "الکرم و الجود من خصالی فهنیئاً لمن تزیّن بخصالی", "Al-karamu va'l-júdu min khiṣálí fa-haní'an li-man tazayyana bi-khiṣálí", Persian},
		{"HW50 passion", "ای ساذج هوی", "Ay sádhij-i hawá", Persian},
		{"HW50 contentment", "حرص را باید گذاشت و بقناعت قانع شد زیرا که لازال حریص محروم بوده و قانع محبوب و مقبول", "Ḥirṣ rá báyad gudhasht va bi-qináʻat qáníʻ shud zírá kih lá-zál ḥaríṣ maḥrúm búdih va qáníʻ maḥbúb va maqbúl", Persian},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tr.Transliterate(tc.input, tc.lang); got != tc.expected {
				t.Errorf("input %s: expected %q, got %q", tc.input, tc.expected, got)
			}
		})
	}
}

func TestLanguageDetection(t *testing.T) {
	tests := []struct {
		name, input string
		expected    Language
	}{
		{"Arabic basmala", "الله الرحمن الرحيم", Arabic},
		{"Persian specific letters", "پروردگار چه کنم", Persian},
		{"Persian common words", "خدا می‌داند", Persian},
		{"Arabic default", "بسم الله", Arabic},
		{"Persian yeh kaf", "ای خدای مهربان", Persian},
		{"Arabic yeh kaf", "في سبيل الله", Arabic},
		{"Persian zwnj", "می‌خواهم بروم", Persian},
		{"empty defaults Arabic", "", Arabic},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := AutoDetectLanguage(tc.input); got != tc.expected {
				t.Errorf("AutoDetectLanguage(%q) = %v, want %v", tc.input, got, tc.expected)
			}
		})
	}
	if IsPersian("پروردگار") != true || IsArabic("الله") != true {
		t.Errorf("IsArabic/IsPersian basic checks failed")
	}
	if IsArabic("") || IsPersian("") {
		t.Errorf("empty text should be neither Arabic nor Persian")
	}
}

// TestNewFromAnyDirectory guards the embedded dictionaries: New must not
// depend on data/*.json relative to the working directory.
func TestNewFromAnyDirectory(t *testing.T) {
	dir := t.TempDir()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig)
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	tr, err := New()
	if err != nil {
		t.Fatalf("New from %s: %v", filepath.Base(dir), err)
	}
	if got := tr.Transliterate("الله", Arabic); got != "Alláh" {
		t.Errorf("got %q, want Alláh", got)
	}
}

func TestDictionariesLoaded(t *testing.T) {
	tr := mustNew(t)
	if len(tr.arWords) < 100 || len(tr.faWords) < 140 {
		t.Errorf("dictionary sizes: ar %d, fa %d", len(tr.arWords), len(tr.faWords))
	}
	if len(tr.vowelDict) < 1900 {
		t.Errorf("vowel dictionary size %d, want ~2000", len(tr.vowelDict))
	}
	if len(tr.known) < 150 {
		t.Errorf("known terms %d, want >=150", len(tr.known))
	}
	t.Logf("ar words %d, fa words %d, known %d, vowel dict %d",
		len(tr.arWords), len(tr.faWords), len(tr.known), len(tr.vowelDict))
}

func BenchmarkArabicTransliteration(b *testing.B) {
	tr, err := New()
	if err != nil {
		b.Fatal(err)
	}
	text := "يا إِلهِي اسْمُكَ شِفائِي وَذِكْرُكَ دَوائِي وَقُرْبُكَ رَجَائِيْ وَحُبُّكَ مُؤْنِسِيْ وَرَحْمَتُكَ طَبِيبِيْ وَمُعِيْنِيْ فِي الدُّنْيا وَالآخِرَةِ وَإِنَّكَ أَنْتَ المُعْطِ العَلِيمُ الحَكِيمُ."
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tr.Transliterate(text, Arabic)
	}
}

func BenchmarkPersianTransliteration(b *testing.B) {
	tr, err := New()
	if err != nil {
		b.Fatal(err)
	}
	text := "اِلهَا مَعبُودا مَلِكا مَلِك اَلمُلُوكا از تو مي‌طلبم تأييد فرمائی و توفيق عطا كنی تا به آنچه سزاوارِ ايّام تو است عمل نمايم"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tr.Transliterate(text, Persian)
	}
}
