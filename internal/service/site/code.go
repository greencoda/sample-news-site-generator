package site

import (
	"slices"
	"strconv"
	"strings"

	"github.com/greencoda/sample-news-site-generator/internal/service/geo"
)

// Languages lists the selectable site languages in code order.
var Languages = []string{"en", "de", "fr", "es", "it", "nl", "pl", "sv", "pt", "zh", "hi", "ja", "ru", "ko"}

// CodeLen is the length of the compact option code in a slug.
const CodeLen = 6

// codeCheck is the modulus of the check value appended to the packed options.
// A random 6 character suffix is accepted as a code only about one time in 500,
// so ordinary site names that happen to contain "__" stay plain names.
const codeCheck = 31

// Capacity is the number of slots each option has in the code, including the
// "auto" slot. It is fixed (and larger than the lists today), so appending a
// value to a list never changes the codes of existing sites. A list may never
// grow beyond its capacity: that needs a new code format.
const (
	capCountry   = 256
	capLang      = 16
	capDate      = 16
	capStructure = 8
	capFrequency = 8
)

// CodeCaps is the capacity of every option, as used by the packing arithmetic.
type CodeCaps struct {
	Country   int `json:"cc"`
	Lang      int `json:"lang"`
	Date      int `json:"date"`
	Structure int `json:"sec"`
	Frequency int `json:"freq"`
}

// CodeSpace is the ordered value lists the compact code is built from. The
// position of a value in its list is part of every existing URL: new values may
// only ever be APPENDED, never inserted or reordered. (The country order is the
// definition order in the geo package.)
type CodeSpace struct {
	Country   []string `json:"cc"`
	Lang      []string `json:"lang"`
	Date      []string `json:"date"`
	Structure []string `json:"sec"`
	Frequency []string `json:"freq"`

	Cap CodeCaps `json:"cap"`
}

// Space returns the lists the compact code is built from.
func Space() CodeSpace {
	s := CodeSpace{
		Lang: Languages, Structure: Structures, Frequency: Frequencies,
		Cap: CodeCaps{Country: capCountry, Lang: capLang, Date: capDate, Structure: capStructure, Frequency: capFrequency},
	}

	for _, c := range geo.Countries() {
		s.Country = append(s.Country, strings.ToLower(c.Code))
	}

	for _, d := range DateLayouts {
		s.Date = append(s.Date, d.ID)
	}

	return s
}

// index is the 1-based position of v in list; 0 means "auto". ok is false for
// a non-empty value that is not in the list.
func index(list []string, v string) (int, bool) {
	if v == "" {
		return 0, true
	}

	i := slices.Index(list, v)

	return i + 1, i >= 0
}

// pick is the inverse of index; ok is false for a slot beyond the list.
func pick(list []string, i int) (string, bool) {
	if i == 0 {
		return "", true
	}

	if i > len(list) {
		return "", false
	}

	return list[i-1], true
}

// EncodeCode packs the options into a fixed-width lower-case base-36 code. It
// returns "" when no option is set, and false for values that cannot be coded.
func (o Options) EncodeCode() (string, bool) {
	if o.IsZero() {
		return "", true
	}

	s := Space()
	lists := [][]string{s.Country, s.Lang, s.Date, s.Structure, s.Frequency}
	caps := []int{s.Cap.Country, s.Cap.Lang, s.Cap.Date, s.Cap.Structure, s.Cap.Frequency}
	values := []string{o.Country, o.Lang, o.Date, o.Structure, o.Frequency}

	n := 0

	for i, list := range lists {
		idx, ok := index(list, values[i])
		if !ok {
			return "", false
		}

		n = n*caps[i] + idx
	}

	n *= 2
	if o.JS {
		n++
	}

	code := strconv.FormatInt(int64(n*codeCheck+n%codeCheck), 36)

	return strings.Repeat("0", CodeLen-len(code)) + code, true
}

// DecodeCode unpacks a code made by EncodeCode. Anything that is not a valid,
// non-empty code reports false.
func DecodeCode(code string) (Options, bool) {
	if len(code) != CodeLen || strings.ToLower(code) != code {
		return Options{}, false
	}

	v, err := strconv.ParseInt(code, 36, 64)
	if err != nil || v < 0 {
		return Options{}, false
	}

	n := int(v / codeCheck)
	if int(v%codeCheck) != n%codeCheck || n == 0 {
		return Options{}, false
	}

	s := Space()

	var o Options

	o.JS = n%2 == 1
	n /= 2

	// Peel the values off in reverse order of EncodeCode.
	fields := []struct {
		list []string
		cap  int
		dst  *string
	}{
		{s.Frequency, s.Cap.Frequency, &o.Frequency}, {s.Structure, s.Cap.Structure, &o.Structure},
		{s.Date, s.Cap.Date, &o.Date}, {s.Lang, s.Cap.Lang, &o.Lang}, {s.Country, s.Cap.Country, &o.Country},
	}

	for _, f := range fields {
		val, ok := pick(f.list, n%f.cap)
		if !ok {
			return Options{}, false
		}

		*f.dst = val
		n /= f.cap
	}

	if n != 0 {
		return Options{}, false
	}

	return o, true
}
