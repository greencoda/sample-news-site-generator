package site

import (
	"strings"
	"time"

	"github.com/greencoda/sample-news-site-generator/internal/service/geo"
	"github.com/greencoda/sample-news-site-generator/internal/service/lexicon"
)

// Category is a news section of a site.
type Category struct {
	Key    string // URL slug, ASCII English
	Label  string // localised
	Parent string // key of the parent section; empty for top-level sections
}

// Path is the section path: "world" or "world/europe".
func (c Category) Path() string {
	if c.Parent != "" {
		return c.Parent + "/" + c.Key
	}

	return c.Key
}

// Page is a static page of a site (About, Gallery, Contact, ...).
type Page struct {
	Slug  string
	Title string
}

// Site kinds.
const (
	KindSections = "sections" // several sections, possibly with subsections
	KindNews     = "news"     // a single "News" stream, no sections
	KindPress    = "press"    // a company site with only "Press releases"
)

// Person is a (fake) member of the newsroom.
type Person struct {
	Name   string
	Role   string
	Seed   string
	Beats  []string // keys of the top-level sections this person writes for
	Covers string   // localised beat labels for display
}

// Theme is the semi-random look & feel of a site.
type Theme struct {
	Hue         int
	Dark        bool
	FontHead    string
	FontBody    string
	Radius      int    // px
	Width       int    // max content width, px
	BaseSize    int    // base font size, px
	HeaderStyle string // centered | split | band
	HomeLayout  string // hero-grid | list | magazine | cards
	CardStyle   string // flat | bordered | shadow

	// Second layer of variation (see extendTheme). Drawn after everything else
	// so adding dimensions never changes the identity of existing sites.
	NavStyle      string // plain | pills | underline | caps
	ArticleLayout string // classic | wide | sidebar | centered
	CardImage     string // top | left | overlay | none
	Footer        string // simple | columns | dark
	Heading       string // bar | underline | caps | boxed
	Density       string // compact | cozy | airy
	Quote         string // bar | big | boxed
	Gallery       string // grid | mosaic | wide
	Tint          string // cool | warm | neutral
	Ratio         string // CSS aspect-ratio of card/article images
	Measure       int    // article text column width, px
	Hue2          int    // secondary accent hue
	Sat           int    // accent saturation, %
	Ticker        bool   // headline ticker above the header
	DropCap       bool
	Summaries     bool // show summaries on cards
}

// Profile is everything about a site that is derived from its slug alone.
type Profile struct {
	Slug string // as in the URL, including any configurator options
	// Seed is the slug without options: the identity of the site, so all
	// generated content derives from it.
	Seed    string
	Name    string
	Topic   string
	Founded int

	Country geo.Country
	City    geo.City
	Address geo.Address
	Phone   string
	Email   string

	Lang     *lexicon.Lang
	HTMLLang string
	DateFmt  string
	Loc      *time.Location

	// Kind is KindSections, KindNews or KindPress. The latter two have exactly
	// one category ("news" / "press-releases") and no subsections.
	Kind       string
	Theme      Theme
	Categories []Category
	// Subs holds the subsections per top-level section key; empty on flat sites.
	Subs  map[string][]Category
	Pages []Page
	Staff []Person

	URLs     URLScheme
	IDOffset int

	// JSRequired sites serve an empty shell that fetches its content with
	// JavaScript, so nothing is readable without running scripts.
	JSRequired bool

	MaxPerDay    int
	WeekdaysOnly bool

	// Frequency is the pinned publishing frequency ("" = the site's own
	// irregular rhythm). PublishDay is the weekday (0 = Sunday) of weekly
	// sites and the day of the month (1-28) of monthly ones.
	Frequency  string
	PublishDay int

	catWeights []int
}

// Flat reports whether the site has no real sections.
func (p *Profile) Flat() bool { return p.Kind != KindSections }

// Writers returns the staff covering a section (everyone on a flat site).
func (p *Profile) Writers(key string) []Person {
	var out []Person

	for _, s := range p.Staff {
		for _, b := range s.Beats {
			if b == key {
				out = append(out, s)

				break
			}
		}
	}

	if len(out) == 0 {
		return p.Staff
	}

	return out
}

// CountryName returns the country name in the site's language.
func (p *Profile) CountryName() string { return p.Country.LocalName(p.Lang.Code) }

// CityName returns the city name in the site's language.
func (p *Profile) CityName() string { return p.Country.LocalCity(p.City, p.Lang.Code) }

// HasSection resolves a section path ("world" or "world/europe").
func (p *Profile) HasSection(path string) (Category, bool) {
	parent, sub, nested := strings.Cut(path, "/")
	if !nested {
		return p.HasCategory(path)
	}

	for _, c := range p.Subs[parent] {
		if c.Key == sub {
			return c, true
		}
	}

	return Category{}, false
}

// HasCategory reports whether key is one of the site's categories.
func (p *Profile) HasCategory(key string) (Category, bool) {
	for _, c := range p.Categories {
		if c.Key == key {
			return c, true
		}
	}

	return Category{}, false
}

// HasPage reports whether slug is one of the site's pages.
func (p *Profile) HasPage(slug string) (Page, bool) {
	for _, pg := range p.Pages {
		if pg.Slug == slug {
			return pg, true
		}
	}

	return Page{}, false
}

// ArticleMeta is the cheap-to-generate part of an article (listings, feeds).
type ArticleMeta struct {
	ID        string // 2006-01-02-N, stable forever
	Date      time.Time
	Published time.Time
	Number    int      // 1-based index within the day
	Category  Category // top-level section
	Sub       Category // subsection; zero value when the article has none
	Headline  string
	TitleSlug string // ASCII headline slug, unique within its day
	Author    string
	Summary   string
	Tags      []string
}

// Article is a full article.
type Article struct {
	ArticleMeta
	Paragraphs []string
	Quote      string
	QuoteAfter int // index of the paragraph the quote follows
}

// Contact holds the data shown on the always-present Contact page.
type Contact struct {
	Address string
	Phone   string
	Email   string
	City    string
	Country string
	Hours   string
}

// PageContent is the generated content of a static page.
type PageContent struct {
	Page
	Paragraphs []string
	Staff      []Person
	Gallery    []GalleryItem
	Contact    *Contact
}

// GalleryItem is one image of the Gallery page.
type GalleryItem struct {
	Seed    string
	Caption string
}

// Section is the section path of the article: "world" or "world/europe".
func (m ArticleMeta) Section() string {
	if m.Sub.Key != "" {
		return m.Sub.Path()
	}

	return m.Category.Key
}

// SectionLabel is the display label: "World" or "World › Europe".
func (m ArticleMeta) SectionLabel() string {
	if m.Sub.Key != "" {
		return m.Category.Label + " › " + m.Sub.Label
	}

	return m.Category.Label
}
