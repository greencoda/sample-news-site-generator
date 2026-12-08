package lexicon_test

import (
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/greencoda/sample-news-site-generator/internal/service/lexicon"
	"github.com/greencoda/sample-news-site-generator/internal/service/rng"
)

func Test_SubLabels(t *testing.T) {
	Convey("Every language labels every subsection", t, func() {
		for _, code := range lexicon.Codes() {
			l := lexicon.Get(code)

			for parent, keys := range lexicon.SubKeys {
				So(keys, ShouldHaveLength, 3)

				for _, key := range keys {
					label := l.SubLabel(parent, key)
					So(label, ShouldNotBeEmpty)
					So(label, ShouldNotEqual, key) // would mean a missing table entry
				}
			}
		}

		So(lexicon.Get("de").SubLabel("sports", "football"), ShouldEqual, "Fußball")
		So(lexicon.Get("zh").SubLabel("world", "europe"), ShouldEqual, "欧洲")
	})
}

func testLang() *lexicon.Lang {
	return &lexicon.Lang{
		Code:       "xx",
		UI:         map[string]string{"greet": "Hello {name}", "quote_fmt": "<{Q}|{PERSON}>", "name_fmt": "{LN}, {FN}"},
		Cats:       map[string]string{"world": "Monde"},
		Nouns:      []string{"noun"},
		Adjs:       []string{"adj"},
		Verbs:      []string{"verb"},
		FirstNames: []string{"Ann"},
		LastNames:  []string{"Lee"},
		Headlines:  []string{"{A} {N} {V}"},
		Sentences:  []string{"{N} {N} in {P} about {T}."},
		Quotes:     []string{"{A} words"},
	}
}

func Test_Registry(t *testing.T) {
	Convey("Get returns the registered language or falls back to English", t, func() {
		So(lexicon.Get("de").Code, ShouldEqual, "de")
		So(lexicon.Get("klingon").Code, ShouldEqual, "en")
	})

	Convey("Codes lists every supported language", t, func() {
		codes := lexicon.Codes()

		So(codes, ShouldContain, "en")
		So(codes, ShouldContain, "zh")
	})
}

func Test_Labels(t *testing.T) {
	l := testLang()

	Convey("T prefers the language, then English, then the key", t, func() {
		So(l.T("greet"), ShouldEqual, "Hello {name}")
		So(l.T("home"), ShouldEqual, lexicon.Get("en").T("home"))
		So(l.T("home"), ShouldNotEqual, "home")
		So(l.T("no-such-key"), ShouldEqual, "no-such-key")
	})

	Convey("Fmt substitutes placeholders", t, func() {
		So(l.Fmt("greet", "name", "Bob"), ShouldEqual, "Hello Bob")
	})

	Convey("Replace ignores a dangling key and leaves unknown placeholders", t, func() {
		So(lexicon.Replace("{a}-{b}-{c}", "a", "1", "b", "2", "dangling"), ShouldEqual, "1-2-{c}")
		So(lexicon.Replace("plain"), ShouldEqual, "plain")
	})

	Convey("Category prefers Cats, then the kind labels, then English", t, func() {
		So(l.Category("world"), ShouldEqual, "Monde")
		So(l.Category("news"), ShouldEqual, "News")
		So(lexicon.Get("de").Category("news"), ShouldEqual, "Nachrichten")
		So(lexicon.Get("de").Category("press-releases"), ShouldEqual, "Pressemitteilungen")
		So(l.Category("unknown"), ShouldEqual, "")
	})

	Convey("SubLabel returns the key for unknown subsections", t, func() {
		So(l.SubLabel("world", "atlantis"), ShouldEqual, "atlantis")
	})

	Convey("SubLabel falls back to English for languages without a table", t, func() {
		So(l.SubLabel("world", "europe"), ShouldEqual, "Europe")
	})
}

func Test_Generation(t *testing.T) {
	l := testLang()
	ctx := lexicon.Ctx{Place: "Zedtown", Topic: "Flowers"}

	Convey("Headline fills known tokens", t, func() {
		So(l.Headline(rng.New("h"), ctx), ShouldEqual, "Adj noun verb")
	})

	Convey("Repeated tokens reuse their first value", t, func() {
		So(l.Sentence(rng.New("s"), ctx), ShouldEqual, "Noun noun in Zedtown about Flowers.")
	})

	Convey("Every token kind is supported", t, func() {
		l := testLang()
		l.Headlines = []string{"{N}{N2}{N3}{A}{A2}{V}{V2}|{P}|{T}|{NUM}|{FN} {LN}"}

		got := l.Headline(rng.New("tokens"), ctx)

		So(got, ShouldStartWith, "Nounnounnounadjadjverbverb|Zedtown|Flowers|")
		So(got, ShouldEndWith, "|Ann Lee")
	})

	Convey("Unknown tokens and unterminated braces are kept verbatim", t, func() {
		l := testLang()
		l.Headlines = []string{"x {BOGUS} y {open"}

		So(l.Headline(rng.New("odd"), ctx), ShouldEqual, "X {BOGUS} y {open")
	})

	Convey("An empty template stays empty", t, func() {
		l := testLang()
		l.Headlines = []string{""}

		So(l.Headline(rng.New("empty"), ctx), ShouldEqual, "")
	})

	Convey("Already capitalised text and non-ASCII letters are handled", t, func() {
		l := testLang()
		l.Headlines = []string{"Ready", "élan"}

		seen := map[string]bool{}
		for i := 0; i < 50; i++ {
			seen[l.Headline(rng.New("cap", string(rune('a'+i%26)), string(rune('a'+i/26))), ctx)] = true
		}

		So(seen, ShouldContainKey, "Ready")
		So(seen, ShouldContainKey, "Élan")
	})

	Convey("Person uses the language's name format", t, func() {
		So(l.Person(rng.New("p")), ShouldEqual, "Lee, Ann")
	})

	Convey("Quote wraps the quote and attribution", t, func() {
		So(l.Quote(rng.New("q"), ctx), ShouldEqual, "<Adj words|Lee, Ann>")
	})

	Convey("Paragraph joins sentences with spaces, or nothing for NoSpace languages", t, func() {
		const one = "Noun noun in Zedtown about Flowers."

		So(l.Paragraph(rng.New("para"), ctx, 2), ShouldEqual, one+" "+one)

		l := testLang()
		l.NoSpace = true

		So(l.Paragraph(rng.New("para"), ctx, 2), ShouldEqual, one+one)
	})

	Convey("Paragraphs returns n paragraphs of 2-4 sentences", t, func() {
		const one = "Noun noun in Zedtown about Flowers."

		got := l.Paragraphs(rng.New("paras"), ctx, 5)

		So(got, ShouldHaveLength, 5)

		for _, p := range got {
			So(strings.Count(p, one), ShouldBeBetweenOrEqual, 2, 4)
		}
	})

	Convey("Real languages produce non-empty text", t, func() {
		for _, code := range lexicon.Codes() {
			lang := lexicon.Get(code)
			r := rng.New("real", code)

			So(lang.Headline(r, ctx), ShouldNotBeBlank)
			So(lang.Sentence(r, ctx), ShouldNotBeBlank)
			So(lang.Quote(r, ctx), ShouldNotBeBlank)
			So(lang.Paragraphs(r, ctx, 2), ShouldHaveLength, 2)
		}
	})
}
