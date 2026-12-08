package translit_test

import (
	"testing"
	"unicode"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/greencoda/sample-news-site-generator/internal/service/translit"
)

func Test_Text_Unchanged(t *testing.T) {
	Convey("Latin-script and unknown languages are returned unchanged", t, func() {
		for _, lang := range []string{"en", "de", "fr", "xx", ""} {
			So(translit.Text(lang, "Florist News"), ShouldEqual, "Florist News")
			So(translit.Needed(lang), ShouldBeFalse)
		}
	})

	Convey("Non-Latin languages need transliteration", t, func() {
		for _, lang := range []string{"ja", "zh", "hi", "ru", "ko"} {
			So(translit.Needed(lang), ShouldBeTrue)
		}
	})
}

func Test_Text_Known(t *testing.T) {
	Convey("Words are written the way they sound", t, func() {
		So(translit.Text("ja", "Florist News"), ShouldEqual, "フロリスト・ネウス")
		So(translit.Text("hi", "Florist News"), ShouldEqual, "फ्लोरिस्ट नेउस")
		So(translit.Text("zh", "Florist News"), ShouldEqual, "夫洛里斯特·内乌斯")
		So(translit.Text("ru", "Florist News"), ShouldEqual, "Флорист Неус")
		So(translit.Text("ko", "Florist News"), ShouldEqual, "프로리스트 네우스")
	})

	Convey("Digits and punctuation stay, and an empty name stays empty", t, func() {
		So(translit.Text("ja", "Post 24"), ShouldEqual, "ポスト・24")
		So(translit.Text("hi", "(Post)"), ShouldEqual, "(पोस्ट)")
		So(translit.Text("zh", ""), ShouldEqual, "")
	})
}

func Test_Text_Rules(t *testing.T) {
	Convey("Each spelling rule produces the expected sounds", t, func() {
		ja := func(s string) string { return translit.Text("ja", s) }

		// consonant digraphs; no letter is dropped for being silent in English
		So(ja("shop"), ShouldEqual, "ショプ")
		So(ja("chip"), ShouldEqual, "チプ")
		So(ja("this"), ShouldEqual, "シス")
		So(ja("phone"), ShouldEqual, "フォネ")
		So(ja("back"), ShouldEqual, "バク")
		So(ja("where"), ShouldEqual, "ウヘレ")
		So(ja("knot"), ShouldEqual, "クノト")
		So(ja("write"), ShouldEqual, "ウリテ")
		So(ja("light"), ShouldEqual, "リグフト")
		So(ja("box"), ShouldEqual, "ボクス")

		// c and q
		So(ja("city"), ShouldEqual, "シティ")
		So(ja("cat"), ShouldEqual, "カト")
		So(ja("quit"), ShouldEqual, "クイト")

		// y and w as consonants and vowels
		So(ja("yes"), ShouldEqual, "エス")
		So(ja("toy"), ShouldEqual, "トイ")
		So(ja("now"), ShouldEqual, "ノウ")
		So(ja("wet"), ShouldEqual, "ウェト")

		// final e, doubled letters and vowels
		So(ja("name"), ShouldEqual, "ナメ")
		So(ja("the"), ShouldEqual, "セ")
		So(ja("be"), ShouldEqual, "ベ")
		So(ja("tre"), ShouldEqual, "トレ")
		So(ja("letter"), ShouldEqual, "レッテル")
		So(ja("ball"), ShouldEqual, "バル")
		So(ja("feed"), ShouldEqual, "フェード")
		So(ja("moon"), ShouldEqual, "モーン")
		So(ja("idea"), ShouldEqual, "イデア")
		So(ja("aid"), ShouldEqual, "アイド")
		So(ja("aaa"), ShouldEqual, "アー")
		So(ja("ng"), ShouldEqual, "ング")
		So(ja("st"), ShouldEqual, "スト")
	})

	Convey("Devanagari handles initial vowels, long vowels and clusters", t, func() {
		hi := func(s string) string { return translit.Text("hi", s) }

		So(hi("st"), ShouldEqual, "स्ट")
		So(hi("ng"), ShouldEqual, "न्ग")
		So(hi("apple"), ShouldEqual, "अप्ले")
		So(hi("moon"), ShouldEqual, "मून")
		So(hi("feed"), ShouldEqual, "फीड")
		So(hi("aaa"), ShouldEqual, "आ")
		So(hi("aid"), ShouldEqual, "अइड")
		So(hi("bat"), ShouldEqual, "बट")
		So(hi("bit"), ShouldEqual, "बिट")
		So(hi("the"), ShouldEqual, "थे")
		So(hi("name"), ShouldEqual, "नमे")
	})

	Convey("Chinese uses a syllable character or a bare-consonant character", t, func() {
		zh := func(s string) string { return translit.Text("zh", s) }

		So(zh("st"), ShouldEqual, "斯特")
		So(zh("bit"), ShouldEqual, "比特")
		So(zh("idea"), ShouldEqual, "伊德阿")
	})
}

func Test_Text_Cyrillic_And_Hangul(t *testing.T) {
	Convey("Russian names are capitalised like the English name", t, func() {
		ru := func(s string) string { return translit.Text("ru", s) }

		So(ru("garden"), ShouldEqual, "Гарден")
		So(ru("yes"), ShouldEqual, "Ес")
		So(ru("yoga"), ShouldEqual, "Ёга")
		So(ru("job"), ShouldEqual, "Джоб")
		So(ru("shop chat"), ShouldEqual, "Шоп Чат")
		So(ru("st"), ShouldEqual, "Ст")
		So(ru("idea"), ShouldEqual, "Идеа")
		So(ru("wow"), ShouldEqual, "Воу")
		So(ru("the"), ShouldEqual, "Те")
		So(ru("box"), ShouldEqual, "Бокс")
		So(ru("Post 24"), ShouldEqual, "Пост 24")
	})

	Convey("Hangul syllables are composed, with n m l r closing the previous syllable", t, func() {
		ko := func(s string) string { return translit.Text("ko", s) }

		So(ko("garden"), ShouldEqual, "갈덴")
		So(ko("tim"), ShouldEqual, "팀")
		So(ko("bar"), ShouldEqual, "발")
		So(ko("jam"), ShouldEqual, "잠")
		So(ko("aln"), ShouldEqual, "알느") // the second closing consonant gets its own syllable
		So(ko("n"), ShouldEqual, "느")    // nothing to close
		So(ko("st"), ShouldEqual, "스트")
		So(ko("wow"), ShouldEqual, "워우")
		So(ko("yes"), ShouldEqual, "예스")
		So(ko("yoga"), ShouldEqual, "요가")
		So(ko("shop"), ShouldEqual, "쇼프")
		So(ko("chat"), ShouldEqual, "차트")
		So(ko("job"), ShouldEqual, "조브")
		So(ko("idea"), ShouldEqual, "이데아")
		So(ko("hotel"), ShouldEqual, "호텔")
		So(ko("Post 24"), ShouldEqual, "포스트 24")
	})
}

func Test_Text_NothingIsDropped(t *testing.T) {
	Convey("Letters that are silent in English are still written", t, func() {
		for lang, want := range map[string][]string{
			"ja": {"ケケ", "クノト", "リグフト", "ナメ"},
			"ru": {"Кеке", "Кнот", "Лигхт", "Наме"},
			"ko": {"케케", "크노트", "리그흐트", "나메"},
			"hi": {"केके", "क्नोट", "लिग्ह्ट", "नमे"},
			"zh": {"克克", "克诺特", "利格赫特", "纳梅"},
		} {
			for i, w := range []string{"keke", "knot", "light", "name"} {
				So(translit.Text(lang, w), ShouldEqual, want[i])
			}
		}
	})
}

func Test_Text_Scripts(t *testing.T) {
	words := []string{
		"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel", "india", "juliet", "kilo", "lima",
		"mike", "november", "oscar", "papa", "quebec", "romeo", "sierra", "tango", "uniform", "victor", "whiskey",
		"xray", "yankee", "zulu", "florist", "harbor", "times", "gazette", "weekly", "daily", "sports", "wire",
		"tech", "garden", "city", "the", "vienna", "post", "news", "journal", "chronicle", "yellow", "wow", "eye",
		"queue", "fizz", "buzz", "jazz", "ugh", "rhythm", "syzygy", "x", "q", "w", "y", "ee", "oo", "aa",
	}

	scripts := map[string]*unicode.RangeTable{
		"ja": unicode.Katakana, "zh": unicode.Han, "hi": unicode.Devanagari, "ru": unicode.Cyrillic, "ko": unicode.Hangul,
	}

	Convey("Every word becomes characters of the language's script only", t, func() {
		for lang, script := range scripts {
			for _, w := range words {
				got := translit.Text(lang, w)
				So(got, ShouldNotBeEmpty)

				for _, ch := range got {
					So(unicode.Is(script, ch) || ch == 'ー' || ch == '्' || unicode.Is(unicode.Devanagari, ch), ShouldBeTrue)
					So(ch < 128, ShouldBeFalse)
				}

				So(translit.Text(lang, w), ShouldEqual, got)
			}
		}
	})
}
