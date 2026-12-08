package site

import (
	"slices"
	"strings"
	"time"

	_ "time/tzdata" // the runtime image has no zoneinfo

	"github.com/greencoda/sample-news-site-generator/internal/service/geo"
	"github.com/greencoda/sample-news-site-generator/internal/service/lexicon"
	"github.com/greencoda/sample-news-site-generator/internal/service/rng"
	"github.com/greencoda/sample-news-site-generator/internal/service/translit"
)

// pagePool are the optional pages; 3-5 of them are picked per site. "contact"
// is always added on top.
var pagePool = []string{"about", "our-story", "gallery", "team", "advertise", "careers", "privacy"}

// Seeds are built from fixed labels plus the slug. Changing the ORDER of draws
// below changes every generated site, so only append new draws at the end.
func (s *Service) buildProfile(slug string) *Profile {
	// Everything but the URL base derives from the seed: the slug without its
	// configurator options, so tweaking an option keeps the rest of the site.
	opts, seed := ParseSlug(slug)

	r := rng.New("profile", seed)

	country := geo.PickCountry(r)

	langCode := "en"
	if country.Lang != "en" && !r.Chance(0.8) {
		langCode = country.Lang
	}

	naturalLang := langCode
	address := geo.NewAddress(r, country, langCode)

	// Overrides run after the natural draws, so the stream below is unchanged.
	if c, ok := geo.ByCode(opts.Country); ok {
		country = c
		langCode = naturalLangFor(seed, c)
	}

	if opts.Lang != "" {
		langCode = opts.Lang
	}

	if country.Code != address.Country.Code || langCode != naturalLang {
		address = geo.NewAddress(rng.New("address", seed, country.Code, langCode), country, langCode)
	}

	lang := lexicon.Get(langCode)

	words := strings.FieldsFunc(seed, func(r rune) bool { return r == '-' || r == '_' })
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}

	name := strings.Join(words, " ")
	topic := seed
	if len(words) > 0 {
		topic = words[0]
	}

	// Sites in a language with its own script show their English name in it.
	name, topic = translit.Text(langCode, name), translit.Text(langCode, topic)

	p := &Profile{
		Slug:    slug,
		Seed:    seed,
		Name:    name,
		Topic:   topic,
		Founded: r.Range(1962, 2023),
		Country: country,
		City:    address.City,
		Address: address,
		Phone:   address.Phone,
		Email:   "newsdesk@" + seed + ".example",
		Lang:    lang,
		Loc:     s.location(address.City.TZ),
		DateFmt: lang.DateFmt,
	}

	p.HTMLLang = langCode
	if langCode == "en" && country.Lang == "en" {
		p.HTMLLang = "en-" + country.Code
	}

	if langCode == "en" && country.DateFmt != "" {
		p.DateFmt = country.DateFmt
	}

	p.JSRequired = opts.JS

	if layout, ok := dateLayouts[opts.Date]; ok {
		p.DateFmt = layout.Layout
	}

	p.Theme = buildTheme(r)
	p.Categories, p.catWeights = buildCategories(r, lang)
	p.Pages = buildPages(r, lang)
	p.Staff = buildStaff(r, lang)

	maxPerDay := []int{1, 2, 3, 5, 10}[r.Weighted([]int{35, 25, 15, 15, 10})]
	p.MaxPerDay = min(maxPerDay, s.cfg.MaxArticlesPerDay)
	p.WeekdaysOnly = r.Chance(0.3)

	extendTheme(r, &p.Theme)
	buildURLs(r, p)

	natural := structure{p.Categories, p.catWeights, p.Pages}

	buildSubsections(r, p)
	buildKind(r, p)
	applyStructure(p, opts.Structure, natural)
	buildBeats(p)
	applyFrequency(p, opts.Frequency, s.cfg.MaxArticlesPerDay)

	return p
}

func buildTheme(r *rng.Source) Theme {
	serif := "Georgia, 'Times New Roman', serif"
	sans := "system-ui, -apple-system, 'Segoe UI', Roboto, 'Helvetica Neue', sans-serif"
	slab := "Rockwell, 'Roboto Slab', 'Courier New', serif"
	narrow := "'Arial Narrow', 'Helvetica Neue', Arial, sans-serif"
	humanist := "'Trebuchet MS', 'Gill Sans', Verdana, sans-serif"

	return Theme{
		Hue:         r.Intn(360),
		Dark:        r.Chance(0.22),
		FontHead:    rng.Pick(r, []string{serif, sans, slab, narrow, humanist}),
		FontBody:    rng.Pick(r, []string{serif, sans, sans, humanist}),
		Radius:      rng.Pick(r, []int{0, 2, 6, 12, 18}),
		Width:       rng.Pick(r, []int{960, 1080, 1180, 1280}),
		BaseSize:    rng.Pick(r, []int{16, 17, 18}),
		HeaderStyle: rng.Pick(r, []string{"centered", "split", "band"}),
		HomeLayout:  rng.Pick(r, []string{"hero-grid", "list", "magazine", "cards"}),
		CardStyle:   rng.Pick(r, []string{"flat", "bordered", "shadow"}),
	}
}

func buildCategories(r *rng.Source, lang *lexicon.Lang) ([]Category, []int) {
	count := r.Range(4, 7)
	order := r.Shuffled(len(lexicon.CategoryKeys))

	cats := make([]Category, count)
	for i := range cats {
		key := lexicon.CategoryKeys[order[i]]
		cats[i] = Category{Key: key, Label: lang.Category(key)}
	}

	// The first sections are the busiest ones.
	weights := []int{6, 5, 4, 3, 2, 2, 1}[:count]

	return cats, weights
}

func buildPages(r *rng.Source, lang *lexicon.Lang) []Page {
	count := r.Range(3, 5)
	chosen := map[int]bool{}

	for _, idx := range r.Shuffled(len(pagePool))[:count] {
		chosen[idx] = true
	}

	pages := make([]Page, 0, count+1)

	for i, slug := range pagePool {
		if chosen[i] {
			pages = append(pages, Page{Slug: slug, Title: lang.T(slug)})
		}
	}

	return append(pages, Page{Slug: "contact", Title: lang.T("contact")})
}

func buildStaff(r *rng.Source, lang *lexicon.Lang) []Person {
	staff := make([]Person, 4)
	for i := range staff {
		staff[i] = Person{
			Name: lang.Person(r),
			Role: lang.T("role" + string(rune('1'+i))),
			Seed: "staff-" + string(rune('1'+i)),
		}
	}

	return staff
}

func loadLocations() map[string]*time.Location {
	out := map[string]*time.Location{}

	for _, name := range geo.AllTimeZones() {
		if loc, err := time.LoadLocation(name); err == nil {
			out[name] = loc
		}
	}

	return out
}

// extendTheme adds the extra design dimensions. It runs after every other draw
// of buildProfile and only ever appends draws, so the sites generated before a
// dimension existed keep their name, location, articles and base design.
func extendTheme(r *rng.Source, t *Theme) {
	// Wider choice of headers and home layouts, layered over the base picks.
	if r.Chance(0.5) {
		t.HeaderStyle = rng.Pick(r, []string{"masthead", "minimal", "dark"})
	}

	if r.Chance(0.55) {
		t.HomeLayout = rng.Pick(r, []string{"mosaic", "columns", "sidebar", "headlines"})
	}

	t.NavStyle = rng.Pick(r, []string{"plain", "pills", "underline", "caps"})
	t.ArticleLayout = rng.Pick(r, []string{"classic", "wide", "sidebar", "centered"})
	t.CardImage = rng.Pick(r, []string{"top", "top", "left", "overlay", "none"})
	t.Footer = rng.Pick(r, []string{"simple", "columns", "dark"})
	t.Heading = rng.Pick(r, []string{"bar", "underline", "caps", "boxed"})
	t.Density = rng.Pick(r, []string{"compact", "cozy", "airy"})
	t.Quote = rng.Pick(r, []string{"bar", "big", "boxed"})
	t.Gallery = rng.Pick(r, []string{"grid", "mosaic", "wide"})
	t.Tint = rng.Pick(r, []string{"cool", "warm", "neutral"})
	t.Ratio = rng.Pick(r, []string{"16 / 9", "4 / 3", "3 / 2", "1 / 1", "21 / 9"})
	t.Measure = rng.Pick(r, []int{620, 700, 760, 840})
	t.Hue2 = (t.Hue + rng.Pick(r, []int{30, 60, 150, 180, 210, 330})) % 360
	t.Sat = r.Range(35, 85)
	t.Ticker = r.Chance(0.3)
	t.DropCap = r.Chance(0.4)
	t.Summaries = r.Chance(0.75)
}

// buildSubsections gives roughly half of the sites a two-level section tree.
// Like extendTheme and buildURLs it only appends draws.
func buildSubsections(r *rng.Source, p *Profile) {
	if !r.Chance(0.5) {
		return
	}

	p.Subs = map[string][]Category{}

	for _, cat := range p.Categories {
		if !r.Chance(0.75) {
			continue
		}

		addSubsections(r, p, cat)
	}
}

// addSubsections gives a section 2-3 of its subsections.
func addSubsections(r *rng.Source, p *Profile, cat Category) {
	keys := lexicon.SubKeys[cat.Key]
	pick := r.Range(2, len(keys))
	chosen := map[int]bool{}

	for _, i := range r.Shuffled(len(keys))[:pick] {
		chosen[i] = true
	}

	for i, key := range keys {
		if chosen[i] {
			p.Subs[cat.Key] = append(p.Subs[cat.Key], Category{Key: key, Label: p.Lang.SubLabel(cat.Key, key), Parent: cat.Key})
		}
	}
}

// buildKind turns some sites into a flat "News" site or a company "Press
// releases" site. It only appends draws; the article streams are unaffected
// because a single category still consumes the same weighted draw.
func buildKind(r *rng.Source, p *Profile) {
	setKind(p, []string{KindSections, KindNews, KindPress}[r.Weighted([]int{68, 18, 14})])
}

// setKind switches a site to a kind; flat kinds get their single category.
func setKind(p *Profile, kind string) {
	p.Kind = kind
	if p.Kind == KindSections {
		return
	}

	key := "news"
	if p.Kind == KindPress {
		key = "press-releases"
	}

	p.Categories = []Category{{Key: key, Label: p.Lang.Category(key)}}
	p.catWeights = []int{1}
	p.Subs = nil

	if p.Kind == KindPress {
		p.Pages = pressPages(p)
	}
}

// pressPages keeps the company-style pages of a press site: no gallery or
// advertising page, always About and Careers.
func pressPages(p *Profile) []Page {
	keep := map[string]bool{"about": true, "careers": true}

	for _, pg := range p.Pages {
		if pg.Slug != "gallery" && pg.Slug != "advertise" {
			keep[pg.Slug] = true
		}
	}

	pages := make([]Page, 0, len(keep)+1)

	for _, slug := range pagePool {
		if keep[slug] {
			pages = append(pages, Page{Slug: slug, Title: p.Lang.T(slug)})
		}
	}

	return append(pages, Page{Slug: "contact", Title: p.Lang.T("contact")})
}

// buildBeats ties every staff member to one or two sections, so that nobody
// writes about everything. Every section has at least one writer. It uses its
// own random stream.
func buildBeats(p *Profile) {
	r := rng.New("beats", p.Seed)
	n := len(p.Staff)

	// A flat site has one stream: the whole newsroom writes for a news site,
	// a communications team of two for a press-release site.
	if p.Flat() {
		writers := n
		if p.Kind == KindPress {
			writers = 2
		}

		for _, i := range r.Shuffled(n)[:writers] {
			p.Staff[i].Beats = []string{p.Categories[0].Key}
		}

		return
	}

	// Round-robin over a shuffled staff list gives everyone a primary beat.
	order := r.Shuffled(n)
	for i, cat := range p.Categories {
		s := &p.Staff[order[i%n]]
		s.Beats = append(s.Beats, cat.Key)
	}

	// Some writers cover a second, different section.
	if len(p.Categories) > 1 {
		for i := range p.Staff {
			s := &p.Staff[i]
			if !r.Chance(0.4) {
				continue
			}

			extra := rng.Pick(r, p.Categories).Key
			if !slices.Contains(s.Beats, extra) {
				s.Beats = append(s.Beats, extra)
			}
		}
	}

	for i := range p.Staff {
		s := &p.Staff[i]

		labels := make([]string, len(s.Beats))
		for j, b := range s.Beats {
			c, _ := p.HasCategory(b)
			labels[j] = c.Label
		}

		s.Covers = strings.Join(labels, " · ")
	}
}

// structure is the part of a profile that the structure option replaces.
type structure struct {
	cats    []Category
	weights []int
	pages   []Page
}

// applyStructure forces the section layout requested by the options on top of
// the natural one; with no request the natural layout stays.
func applyStructure(p *Profile, want string, natural structure) {
	if want == "" {
		return
	}

	p.Categories, p.catWeights, p.Pages = slices.Clone(natural.cats), natural.weights, slices.Clone(natural.pages)
	p.Subs = nil
	p.Kind = KindSections

	switch want {
	case StructureSingle:
		setKind(p, KindNews)
	case StructurePress:
		setKind(p, KindPress)
	case StructureNested:
		r := rng.New("subs", p.Seed)
		p.Subs = map[string][]Category{}

		for _, cat := range p.Categories {
			addSubsections(r, p, cat)
		}
	}
}

// naturalLangFor is a site's language when only its country is chosen: English
// most of the time, otherwise the country's own.
func naturalLangFor(seed string, c geo.Country) string {
	if c.Lang == "en" || rng.New("lang", seed, c.Code).Chance(0.8) {
		return "en"
	}

	return c.Lang
}

// applyFrequency pins the publishing rhythm. It runs last and uses its own
// random stream, so sites without the option are unchanged.
func applyFrequency(p *Profile, frequency string, maxArticlesPerDay int) {
	if frequency == "" {
		return
	}

	r := rng.New("frequency", p.Seed)
	p.Frequency = frequency

	switch frequency {
	case FrequencyMulti:
		p.MaxPerDay, p.WeekdaysOnly = maxArticlesPerDay, false
	case FrequencyWeekdays:
		p.MaxPerDay, p.WeekdaysOnly = min(3, maxArticlesPerDay), true
	case FrequencyWeekly:
		p.PublishDay = r.Intn(7)
	case FrequencyMonthly:
		p.PublishDay = r.Range(1, 28)
	}
}
