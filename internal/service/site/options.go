package site

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/greencoda/sample-news-site-generator/internal/service/geo"
	"github.com/greencoda/sample-news-site-generator/internal/service/lexicon"
)

// Structure options: how a site's sections are laid out.
const (
	StructureSingle = "single" // one "News" stream, no sections
	StructurePress  = "press"  // company site with one "Press releases" stream
	StructureMulti  = "multi"  // several sections
	StructureNested = "nested" // several sections, every one with subsections
)

// Structures lists the structure options in display order.
var Structures = []string{StructureSingle, StructurePress, StructureMulti, StructureNested}

// Frequency options: how often a site publishes.
const (
	FrequencyMulti    = "multi"    // several articles a day, every day
	FrequencyDaily    = "daily"    // exactly one article every day
	FrequencyWeekdays = "weekdays" // one to three articles, Monday to Friday
	FrequencyWeekly   = "weekly"   // one article a week
	FrequencyMonthly  = "monthly"  // one article a month
)

// Frequencies lists the publishing frequency options in display order.
var Frequencies = []string{FrequencyMulti, FrequencyDaily, FrequencyWeekdays, FrequencyWeekly, FrequencyMonthly}

// DateLayout is a selectable date format.
type DateLayout struct {
	ID     string
	Layout string // Go time layout
}

// DateLayouts lists the selectable date formats in display order.
var DateLayouts = []DateLayout{
	{"dmy", "02/01/2006"},
	{"mdy", "01/02/2006"},
	{"ymd", "2006-01-02"},
	{"dot", "02.01.2006"},
	{"longus", "January 2, 2006"},
	{"longuk", "2 January 2006"},
	{"short", "2 Jan 2006"},
	{"cjk", "2006年1月2日"},
}

var dateLayouts = func() map[string]DateLayout {
	out := make(map[string]DateLayout, len(DateLayouts))
	for _, d := range DateLayouts {
		out[d.ID] = d
	}

	return out
}()

// Options pin down properties that a site would otherwise pick on its own.
// Zero values mean "let the site decide". They travel inside the slug, after a
// double underscore, either as a compact code ("florist-news__0k3x9", see
// EncodeCode) or spelled out ("florist-news__cc-de_lang-de_date-ymd_sec-nested").
// Slug always produces the compact form; ParseSlug accepts both.
type Options struct {
	Country   string // ISO code, lower-case
	Lang      string // language code
	Date      string // DateLayout ID
	Structure string // Structure* value
	Frequency string // Frequency* value
	JS        bool   // the site renders in the browser: unreadable without JavaScript
}

// optionSep separates the site name from its options inside a slug.
const optionSep = "__"

// MaxSlug is the longest slug the service accepts.
const MaxSlug = 63

var nameJunk = regexp.MustCompile(`[^a-z0-9_-]+`)

// ParseSlug splits a slug into its options and the plain site name. A slug
// whose suffix is not a valid option list is a plain slug with no options.
func ParseSlug(slug string) (Options, string) {
	i := strings.LastIndex(slug, optionSep)
	if i <= 0 {
		return Options{}, slug
	}

	suffix := slug[i+len(optionSep):]
	if o, ok := DecodeCode(suffix); ok {
		return o, slug[:i]
	}

	o, ok := parseSpelled(suffix)
	if !ok {
		return Options{}, slug
	}

	return o, slug[:i]
}

// parseSpelled reads the spelled-out option list, e.g. "cc-de_lang-de_js-on".
func parseSpelled(list string) (Options, bool) {
	var o Options

	seen := map[string]bool{}

	for _, tok := range strings.Split(list, "_") {
		key, val, ok := strings.Cut(tok, "-")
		if !ok || seen[key] || !o.set(key, val) {
			return Options{}, false
		}

		seen[key] = true
	}

	return o, true
}

// spelledOut writes the options in the spelled-out form. It is used for
// countries the compact code cannot hold, and is only returned when it reads
// back to the same options.
func (o Options) spelledOut() (string, bool) {
	var parts []string

	add := func(key, val string) {
		if val != "" {
			parts = append(parts, key+"-"+val)
		}
	}

	add("cc", o.Country)
	add("lang", o.Lang)
	add("date", o.Date)
	add("sec", o.Structure)
	add("freq", o.Frequency)

	if o.JS {
		add("js", "on")
	}

	code := strings.Join(parts, "_")

	back, ok := parseSpelled(code)

	return code, ok && back == o
}

func (o *Options) set(key, val string) bool {
	switch key {
	case "cc":
		c, ok := geo.ByCode(val)
		o.Country = strings.ToLower(c.Code)

		return ok
	case "lang":
		o.Lang = val

		return lexicon.Get(val).Code == val
	case "date":
		_, ok := dateLayouts[val]
		o.Date = val

		return ok
	case "js":
		o.JS = val == "on"

		return o.JS
	case "sec":
		o.Structure = val

		return slices.Contains(Structures, val)
	case "freq":
		o.Frequency = val

		return slices.Contains(Frequencies, val)
	}

	return false
}

// IsZero reports whether no option is set.
func (o Options) IsZero() bool { return o == Options{} }

// SanitizeName turns free text into a valid site name: lower case, only
// [a-z0-9_-], no leading or trailing separators, no "__".
func SanitizeName(name string) string {
	name = nameJunk.ReplaceAllString(strings.ToLower(strings.TrimSpace(name)), "-")

	for strings.Contains(name, "__") {
		name = strings.ReplaceAll(name, "__", "_")
	}

	return strings.Trim(name, "_-")
}

// Slug builds the URL slug of site name with these options.
func (o Options) Slug(name string) (string, error) {
	name = SanitizeName(name)
	if name == "" {
		return "", errors.New("site name is empty")
	}

	code, ok := o.EncodeCode()
	if !ok {
		code, ok = o.spelledOut()
	}

	if !ok {
		return "", errors.New("invalid option value")
	}

	slug := name
	if code != "" {
		slug += optionSep + code
	}

	if len(slug) > MaxSlug {
		return "", fmt.Errorf("site name too long: slug would be %d characters, the limit is %d", len(slug), MaxSlug)
	}

	return slug, nil
}
