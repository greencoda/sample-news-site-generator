// Package lexicon generates deterministic, plausible-looking (but meaningless)
// newsroom text from small per-language word banks and sentence templates.
// There is no model involved: output is a pure function of the random source.
package lexicon

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/greencoda/sample-news-site-generator/internal/service/rng"
)

// CategoryKeys is the ordered list of category slugs a site can pick from.
// Slugs are always ASCII English; labels are localised via Lang.Cats.
var CategoryKeys = []string{
	"world", "local", "business", "technology", "sports",
	"culture", "health", "science", "opinion", "lifestyle",
}

// Lang is the word bank for one language.
type Lang struct {
	Code    string
	DateFmt string // Go time layout
	NoSpace bool   // join sentences without spaces (Chinese)

	UI   map[string]string // interface labels, see T
	Cats map[string]string // category slug -> label

	Nouns, Adjs, Verbs    []string
	Headlines, Sentences  []string
	Quotes                []string
	FirstNames, LastNames []string
}

// Ctx carries site-specific words into text templates.
type Ctx struct {
	Place string // e.g. the publishing city
	Topic string // first word of the site slug, title-cased
}

// Get returns the Lang for a code, falling back to English.
func Get(code string) *Lang {
	if l, ok := langs[code]; ok {
		return l
	}

	return langs["en"]
}

// Codes lists the supported language codes.
func Codes() []string {
	out := make([]string, 0, len(langs))
	for code := range langs {
		out = append(out, code)
	}

	return out
}

// T returns a UI label, falling back to English, then to the key itself.
func (l *Lang) T(key string) string {
	if v, ok := l.UI[key]; ok {
		return v
	}

	if v, ok := langs["en"].UI[key]; ok {
		return v
	}

	return key
}

// Fmt returns a UI label with {placeholders} replaced by key/value pairs.
func (l *Lang) Fmt(key string, kv ...string) string {
	return Replace(l.T(key), kv...)
}

// Category returns the localised label of a category slug.
func (l *Lang) Category(slug string) string {
	if v, ok := l.Cats[slug]; ok {
		return v
	}

	if v, ok := kindLabels[l.Code][slug]; ok {
		return v
	}

	return kindLabels["en"][slug]
}

// Replace substitutes {key} placeholders; kv is key,value,key,value...
func Replace(s string, kv ...string) string {
	pairs := make([]string, 0, len(kv))

	for i := 0; i+1 < len(kv); i += 2 {
		pairs = append(pairs, "{"+kv[i]+"}", kv[i+1])
	}

	return strings.NewReplacer(pairs...).Replace(s)
}

// ---- text generation ------------------------------------------------------

type filler struct {
	lang *Lang
	r    *rng.Source
	ctx  Ctx
	seen map[string]string
}

func (f *filler) token(name string) string {
	if v, ok := f.seen[name]; ok {
		return v
	}

	var v string

	switch name {
	case "N", "N2", "N3":
		v = rng.Pick(f.r, f.lang.Nouns)
	case "A", "A2":
		v = rng.Pick(f.r, f.lang.Adjs)
	case "V", "V2":
		v = rng.Pick(f.r, f.lang.Verbs)
	case "P":
		v = f.ctx.Place
	case "T":
		v = f.ctx.Topic
	case "NUM":
		v = strconv.Itoa(f.r.Range(3, 12))
	case "FN":
		v = rng.Pick(f.r, f.lang.FirstNames)
	case "LN":
		v = rng.Pick(f.r, f.lang.LastNames)
	default:
		return "{" + name + "}"
	}

	f.seen[name] = v

	return v
}

func (l *Lang) fill(r *rng.Source, ctx Ctx, tmpl string) string {
	f := filler{lang: l, r: r, ctx: ctx, seen: make(map[string]string, 6)}

	var b strings.Builder

	b.Grow(len(tmpl) + 32)

	for i := 0; i < len(tmpl); {
		if tmpl[i] != '{' {
			b.WriteByte(tmpl[i])
			i++

			continue
		}

		end := strings.IndexByte(tmpl[i:], '}')
		if end < 0 {
			b.WriteString(tmpl[i:])

			break
		}

		b.WriteString(f.token(tmpl[i+1 : i+end]))
		i += end + 1
	}

	return upperFirst(b.String())
}

// Headline returns a headline without trailing punctuation.
func (l *Lang) Headline(r *rng.Source, ctx Ctx) string {
	return l.fill(r, ctx, rng.Pick(r, l.Headlines))
}

// Sentence returns one full sentence.
func (l *Lang) Sentence(r *rng.Source, ctx Ctx) string {
	return l.fill(r, ctx, rng.Pick(r, l.Sentences))
}

// Person returns a "First Last" name in the language's order.
func (l *Lang) Person(r *rng.Source) string {
	return Replace(l.T("name_fmt"), "FN", rng.Pick(r, l.FirstNames), "LN", rng.Pick(r, l.LastNames))
}

// Quote returns a pull quote with attribution.
func (l *Lang) Quote(r *rng.Source, ctx Ctx) string {
	q := l.fill(r, ctx, rng.Pick(r, l.Quotes))

	return Replace(l.T("quote_fmt"), "Q", q, "PERSON", l.Person(r))
}

// Paragraph returns a paragraph of n sentences.
func (l *Lang) Paragraph(r *rng.Source, ctx Ctx, n int) string {
	sep := " "
	if l.NoSpace {
		sep = ""
	}

	parts := make([]string, n)
	for i := range parts {
		parts[i] = l.Sentence(r, ctx)
	}

	return strings.Join(parts, sep)
}

// Paragraphs returns n paragraphs of 2-4 sentences each.
func (l *Lang) Paragraphs(r *rng.Source, ctx Ctx, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = l.Paragraph(r, ctx, r.Range(2, 4))
	}

	return out
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}

	first, size := utf8.DecodeRuneInString(s)
	if unicode.IsUpper(first) {
		return s
	}

	return string(unicode.ToUpper(first)) + s[size:]
}
