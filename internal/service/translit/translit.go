// Package translit renders English site names in the script of the site's
// language (Japanese katakana, Devanagari, Chinese characters, Cyrillic, Korean Hangul). It is a small,
// deterministic, rule-based phonetic transliteration, not a translation: it
// reads the English spelling roughly the way it sounds and writes the sounds in
// the target script.
package translit

import (
	"strings"
	"unicode"
)

// Text transliterates every word of s for the language code. Languages written
// in the Latin alphabet (and unknown codes) return s unchanged.
func Text(lang, s string) string {
	r, ok := renderers[lang]
	if !ok {
		return s
	}

	words := strings.Fields(s)
	for i, w := range words {
		words[i] = word(r, w)

		if r.capitalize {
			words[i] = upperFirst(words[i])
		}
	}

	return strings.Join(words, r.sep)
}

// Needed reports whether lang is written in a script other than Latin that
// Text can produce.
func Needed(lang string) bool {
	_, ok := renderers[lang]

	return ok
}

// unit is one sound of a word: an optional consonant and an optional vowel.
type unit struct {
	cons   string // "" for a bare vowel; sh, ch, th are single consonants
	vowel  byte   // a e i o u, or 0 for a consonant without a vowel
	long   bool   // the vowel was doubled (ee, oo)
	double bool   // the consonant was doubled (tt)
}

type renderer struct {
	sep        string
	render     func(units []unit) string
	capitalize bool // the script has letter case: words start upper-case, like the English name
}

var renderers = map[string]renderer{
	"ja": {sep: "・", render: katakana},
	"zh": {sep: "·", render: hanzi},
	"hi": {sep: " ", render: devanagari},
	"ru": {sep: " ", render: cyrillic, capitalize: true},
	"ko": {sep: " ", render: hangul},
}

// word transliterates one whitespace-free word; runs of ASCII letters are
// converted, digits and punctuation stay.
func word(r renderer, w string) string {
	var (
		out strings.Builder
		run strings.Builder
	)

	flush := func() {
		if run.Len() > 0 {
			out.WriteString(r.render(units(strings.ToLower(run.String()))))
			run.Reset()
		}
	}

	for _, ch := range w {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') {
			run.WriteRune(ch)

			continue
		}

		flush()
		out.WriteRune(ch)
	}

	flush()

	return out.String()
}

type token struct {
	cons  string
	vowel byte
}

func isVowelLetter(ch byte) bool { return strings.IndexByte("aeiou", ch) >= 0 }

// tokens splits a lower-case ASCII word into consonant and vowel sounds. Every
// letter is written: nothing is dropped for being silent in English ("keke"
// stays ke-ke, "knot" keeps its k, "light" its g and h).
func tokens(w string) []token {
	var out []token

	for i := 0; i < len(w); {
		ch := w[i]
		next := byte(0)

		if i+1 < len(w) {
			next = w[i+1]
		}

		pair := ""
		if next != 0 {
			pair = w[i : i+2]
		}

		switch {
		case isVowelLetter(ch):
			out = append(out, token{vowel: ch})
			i++
		case ch == 'y' && i > 0 && !isVowelLetter(next):
			out = append(out, token{vowel: 'i'})
			i++
		case ch == 'w' && i > 0 && !isVowelLetter(next):
			out = append(out, token{vowel: 'u'})
			i++
		case pair == "sh" || pair == "ch" || pair == "th":
			out = append(out, token{cons: pair})
			i += 2
		case pair == "ph":
			out = append(out, token{cons: "f"})
			i += 2
		case ch == 'x':
			out = append(out, token{cons: "k"}, token{cons: "s"})
			i++
		case ch == 'c':
			c := "k"
			if next == 'e' || next == 'i' || next == 'y' {
				c = "s"
			}

			out = append(out, token{cons: c})
			i++
		case ch == 'q':
			out = append(out, token{cons: "k"})
			i++
		default:
			out = append(out, token{cons: string(ch)})
			i++
		}
	}

	return out
}

// units groups tokens into sounds: a consonant takes the vowel that follows it,
// doubled consonants and doubled vowels are folded into flags.
func units(w string) []unit {
	var (
		out  []unit
		prev token
	)

	for _, tok := range tokens(w) {
		switch {
		case tok.vowel != 0:
			last := len(out) - 1

			switch {
			case last >= 0 && prev.vowel == tok.vowel:
				out[last].long = true
			case last >= 0 && prev.vowel == 0 && out[last].vowel == 0:
				out[last].vowel = tok.vowel
			default:
				out = append(out, unit{vowel: tok.vowel})
			}
		case prev.cons == tok.cons && prev.vowel == 0 && len(out) > 0:
			out[len(out)-1].double = true
		default:
			out = append(out, unit{cons: tok.cons})
		}

		prev = tok
	}

	return out
}

// upperFirst upper-cases the first letter. Words are never empty (they come
// from strings.Fields and a letter always yields sounds).
func upperFirst(s string) string {
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])

	return string(runes)
}
