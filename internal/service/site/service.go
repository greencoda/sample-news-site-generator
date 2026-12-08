// Package site generates complete fake news sites out of a slug.
//
// Everything is a pure function of (slug, calendar date, article number), so a
// site looks the same on every call and on every replica, and an article
// published "today" keeps its content and its date forever.
package site

import (
	"strconv"
	"strings"
	"time"

	"go.uber.org/fx"

	site_config "github.com/greencoda/sample-news-site-generator/internal/config/site"
	"github.com/greencoda/sample-news-site-generator/internal/service/geo"
	"github.com/greencoda/sample-news-site-generator/internal/service/lexicon"
	"github.com/greencoda/sample-news-site-generator/internal/service/rng"
)

const dayKeyLayout = "2006-01-02"

type IService interface {
	// Profile builds the site description for a (lower-case) slug.
	Profile(slug string) *Profile
	// Today is the current calendar date in the site's time zone (midnight).
	Today(p *Profile) time.Time
	// Latest lists visible articles newest first, optionally of one section
	// ("world" or "world/europe"; a parent includes its subsections),
	// and the total number of matching articles.
	Latest(p *Profile, category string, offset, limit int) ([]ArticleMeta, int)
	// All lists every visible article newest first (sitemaps).
	All(p *Profile) []ArticleMeta
	// Article returns the article published on a date (YYYY-MM-DD), number n (1-based).
	Article(p *Profile, date string, n int) (*Article, bool)
	// ArticleByID resolves a site-specific numeric article ID.
	ArticleByID(p *Profile, id int) (*Article, bool)
	// ArticleBySlug finds the article of a date with the given headline slug.
	ArticleBySlug(p *Profile, date, titleSlug string) (*Article, bool)
	// ArticleCategory returns the category of an article ID ("2006-01-02-N"),
	// used to pick a matching illustration. Publish time is not checked.
	ArticleCategory(p *Profile, id string) (Category, bool)
	// Related returns up to limit other articles, preferring the same category.
	Related(p *Profile, a *Article, limit int) []ArticleMeta
	// Page generates a static page.
	Page(p *Profile, slug string) (*PageContent, bool)
}

type Service struct {
	cfg       *site_config.Config
	now       func() time.Time
	locations map[string]*time.Location
}

type ServiceParams struct {
	fx.In

	Config *site_config.Config
}

func NewService(params ServiceParams) IService {
	return NewServiceWithClock(params.Config, time.Now)
}

// NewServiceWithClock lets tests pin "now".
func NewServiceWithClock(cfg *site_config.Config, now func() time.Time) IService {
	return &Service{cfg: cfg, now: now, locations: loadLocations()}
}

func (s *Service) location(tz string) *time.Location {
	if loc, ok := s.locations[tz]; ok {
		return loc
	}

	return time.UTC
}

func (s *Service) Profile(slug string) *Profile {
	return s.buildProfile(slug)
}

func (s *Service) Today(p *Profile) time.Time {
	n := s.now().In(p.Loc)

	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, p.Loc)
}

func (s *Service) firstDay(p *Profile) time.Time {
	return s.Today(p).AddDate(0, -s.cfg.HistoryMonths, 0)
}

// dayCount is how many articles the site publishes on a day.
func dayCount(p *Profile, day time.Time) int {
	switch p.Frequency {
	case FrequencyDaily:
		return 1
	case FrequencyWeekly:
		return boolToInt(int(day.Weekday()) == p.PublishDay)
	case FrequencyMonthly:
		return boolToInt(day.Day() == p.PublishDay)
	}

	r := rng.New(p.Seed, "day", day.Format(dayKeyLayout))

	if p.WeekdaysOnly && (day.Weekday() == time.Saturday || day.Weekday() == time.Sunday) {
		return 0
	}

	if r.Chance(0.06) {
		return 0
	}

	return 1 + r.Intn(p.MaxPerDay)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}

	return 0
}

// publishedAt spreads the n articles of a day over 06:00-22:00 local time.
func publishedAt(p *Profile, day time.Time, idx, n int) time.Time {
	r := rng.New(p.Seed, "time", day.Format(dayKeyLayout), strconv.Itoa(idx))

	slot := 16 * 60 / n
	minute := 6*60 + idx*slot + r.Intn(slot)

	return time.Date(day.Year(), day.Month(), day.Day(), 0, minute, 0, 0, p.Loc)
}

func articleRNG(p *Profile, day time.Time, idx int, label string) *rng.Source {
	return rng.New(p.Seed, label, day.Format(dayKeyLayout), strconv.Itoa(idx))
}

// pickCategory must stay the very first draw of the "article" source.
func pickCategory(p *Profile, r *rng.Source) Category {
	return p.Categories[r.Weighted(p.catWeights)]
}

func categoryOf(p *Profile, day time.Time, idx int) Category {
	return pickCategory(p, articleRNG(p, day, idx, "article"))
}

// subOf picks the subsection of an article from its own random stream (so it
// never disturbs the headline/body streams). 15% of articles of a section with
// subsections sit directly in the parent section.
func subOf(p *Profile, day time.Time, idx int, cat Category) (Category, bool) {
	subs := p.Subs[cat.Key]
	if len(subs) == 0 {
		return Category{}, false
	}

	r := articleRNG(p, day, idx, "sub")
	if r.Chance(0.15) {
		return Category{}, false
	}

	return rng.Pick(r, subs), true
}

// inSection reports whether an article belongs to a section path; "world"
// includes all of its subsections.
func inSection(p *Profile, day time.Time, idx int, section string) bool {
	key, sub, nested := strings.Cut(section, "/")

	cat := categoryOf(p, day, idx)
	if cat.Key != key {
		return false
	}

	if !nested {
		return true
	}

	got, ok := subOf(p, day, idx, cat)

	return ok && got.Key == sub
}

func (s *Service) walk(p *Profile, fn func(day time.Time, idx, n int, published time.Time) bool) {
	now := s.now()
	first := s.firstDay(p)

	for day := s.Today(p); !day.Before(first); day = day.AddDate(0, 0, -1) {
		n := dayCount(p, day)

		for idx := n - 1; idx >= 0; idx-- {
			published := publishedAt(p, day, idx, n)
			if published.After(now) {
				continue
			}

			if !fn(day, idx, n, published) {
				return
			}
		}
	}
}

func (s *Service) Latest(p *Profile, category string, offset, limit int) ([]ArticleMeta, int) {
	var (
		items []ArticleMeta
		total int
	)

	s.walk(p, func(day time.Time, idx, n int, published time.Time) bool {
		if category != "" && !inSection(p, day, idx, category) {
			return true
		}

		if total >= offset && len(items) < limit {
			items = append(items, buildMeta(p, day, idx, published))
		}

		total++

		return true
	})

	return items, total
}

func (s *Service) All(p *Profile) []ArticleMeta {
	var items []ArticleMeta

	s.walk(p, func(day time.Time, idx, n int, published time.Time) bool {
		items = append(items, buildMeta(p, day, idx, published))

		return true
	})

	return items
}

func (s *Service) Article(p *Profile, date string, n int) (*Article, bool) {
	day, err := time.ParseInLocation(dayKeyLayout, date, p.Loc)
	if err != nil || n < 1 {
		return nil, false
	}

	if day.Before(s.firstDay(p)) || day.After(s.Today(p)) {
		return nil, false
	}

	count := dayCount(p, day)
	if n > count {
		return nil, false
	}

	idx := n - 1

	published := publishedAt(p, day, idx, count)
	if published.After(s.now()) {
		return nil, false
	}

	meta := buildMeta(p, day, idx, published)
	r := articleRNG(p, day, idx, "body")
	ctx := textCtx(p, r)

	paragraphs := p.Lang.Paragraphs(r, ctx, r.Range(4, 8))
	quoteAfter := min(1, len(paragraphs)-1)

	return &Article{
		ArticleMeta: meta,
		Paragraphs:  paragraphs,
		Quote:       p.Lang.Quote(r, ctx),
		QuoteAfter:  quoteAfter,
	}, true
}

func (s *Service) ArticleByID(p *Profile, id int) (*Article, bool) {
	date, n, ok := p.DecodeArticleID(id)
	if !ok {
		return nil, false
	}

	return s.Article(p, date, n)
}

func (s *Service) ArticleBySlug(p *Profile, date, slug string) (*Article, bool) {
	day, err := time.ParseInLocation(dayKeyLayout, date, p.Loc)
	if err != nil {
		return nil, false
	}

	count := dayCount(p, day)

	for n := 1; n <= count; n++ {
		meta := buildMeta(p, day, n-1, day)
		if meta.TitleSlug == slug {
			return s.Article(p, date, n)
		}
	}

	return nil, false
}

func (s *Service) ArticleCategory(p *Profile, id string) (Category, bool) {
	if len(id) < 12 || id[10] != '-' {
		return Category{}, false
	}

	n, err := strconv.Atoi(id[11:])
	if err != nil || n < 1 {
		return Category{}, false
	}

	day, err := time.ParseInLocation(dayKeyLayout, id[:10], p.Loc)
	if err != nil || day.Before(s.firstDay(p)) || day.After(s.Today(p)) || n > dayCount(p, day) {
		return Category{}, false
	}

	return categoryOf(p, day, n-1), true
}

func (s *Service) Related(p *Profile, a *Article, limit int) []ArticleMeta {
	same, _ := s.Latest(p, a.Section(), 0, limit+1)

	out := make([]ArticleMeta, 0, limit)

	for _, m := range same {
		if m.ID != a.ID && len(out) < limit {
			out = append(out, m)
		}
	}

	if len(out) < limit {
		more, _ := s.Latest(p, "", 0, limit+len(out)+1)
		for _, m := range more {
			if m.ID != a.ID && len(out) < limit && !containsID(out, m.ID) {
				out = append(out, m)
			}
		}
	}

	return out
}

func containsID(items []ArticleMeta, id string) bool {
	for _, m := range items {
		if m.ID == id {
			return true
		}
	}

	return false
}

// textCtx picks the "place" of a text: usually the home city, sometimes elsewhere.
func textCtx(p *Profile, r *rng.Source) lexicon.Ctx {
	place := p.CityName()
	if r.Chance(0.4) {
		place = rng.Pick(r, geo.AllCityNames())
	}

	return lexicon.Ctx{Place: place, Topic: p.Topic}
}

func buildMeta(p *Profile, day time.Time, idx int, published time.Time) ArticleMeta {
	r := articleRNG(p, day, idx, "article")
	cat := pickCategory(p, r)
	ctx := textCtx(p, r)

	headline := p.Lang.Headline(r, ctx)
	number := idx + 1
	id := day.Format(dayKeyLayout) + "-" + strconv.Itoa(number)

	sub, _ := subOf(p, day, idx, cat)

	tags := make([]string, 0, 3)
	for i := r.Range(2, 3); i > 0; i-- {
		tags = append(tags, rng.Pick(r, p.Lang.Nouns))
	}

	return ArticleMeta{
		ID:        id,
		Date:      day,
		Published: published,
		Number:    number,
		Category:  cat,
		Sub:       sub,
		Headline:  headline,
		TitleSlug: titleSlug(p, day, idx, headline),
		Author:    rng.Pick(r, p.Writers(cat.Key)).Name,
		Summary:   p.Lang.Sentence(r, ctx),
		Tags:      tags,
	}
}

// titleSlug is the headline slug, made unique within the day by suffixing the
// article number when an earlier article of the same day has the same slug.
func titleSlug(p *Profile, day time.Time, idx int, headline string) string {
	base := slugOf(headline)

	for j := 0; j < idx; j++ {
		r := articleRNG(p, day, j, "article")
		pickCategory(p, r)

		if slugOf(p.Lang.Headline(r, textCtx(p, r))) == base {
			return base + "-" + strconv.Itoa(idx+1)
		}
	}

	return base
}

func slugOf(headline string) string {
	if s := slugify(headline); s != "" {
		return s
	}

	return "article"
}

func (s *Service) Page(p *Profile, slug string) (*PageContent, bool) {
	page, ok := p.HasPage(slug)
	if !ok {
		return nil, false
	}

	r := rng.New(p.Seed, "page", slug)
	ctx := lexicon.Ctx{Place: p.CityName(), Topic: p.Topic}
	args := []string{"name", p.Name, "city", p.CityName(), "country", p.CountryName(), "year", strconv.Itoa(p.Founded)}

	content := &PageContent{Page: page}

	switch slug {
	case "about":
		content.Paragraphs = append([]string{p.Lang.Fmt("about_intro", args...)}, p.Lang.Paragraphs(r, ctx, r.Range(3, 5))...)
	case "our-story":
		content.Paragraphs = append([]string{p.Lang.Fmt("story_intro", args...)}, p.Lang.Paragraphs(r, ctx, r.Range(4, 6))...)
	case "team":
		content.Staff = p.Staff
		content.Paragraphs = p.Lang.Paragraphs(r, ctx, 1)
	case "gallery":
		content.Paragraphs = []string{p.Lang.T("gallery_intro")}

		for i := 0; i < 12; i++ {
			content.Gallery = append(content.Gallery, GalleryItem{
				Seed:    "gallery-" + strconv.Itoa(i+1),
				Caption: p.Lang.Headline(r, ctx),
			})
		}
	case "contact":
		content.Paragraphs = []string{
			p.Lang.Fmt("contact_intro", args...),
			p.Lang.Fmt("publishing_from", args...),
		}
		content.Contact = &Contact{
			Address: p.Address.Line,
			Phone:   p.Phone,
			Email:   p.Email,
			City:    p.CityName(),
			Country: p.CountryName(),
			Hours:   p.Lang.T("hours_text"),
		}
	default:
		content.Paragraphs = p.Lang.Paragraphs(r, ctx, r.Range(3, 5))
	}

	return content, true
}

var asciiFold = strings.NewReplacer(
	"à", "a", "á", "a", "â", "a", "ã", "a", "ä", "a", "å", "a", "ą", "a",
	"ç", "c", "ć", "c", "è", "e", "é", "e", "ê", "e", "ë", "e", "ę", "e",
	"ì", "i", "í", "i", "î", "i", "ï", "i", "ł", "l", "ñ", "n", "ń", "n",
	"ò", "o", "ó", "o", "ô", "o", "õ", "o", "ö", "o", "ø", "o",
	"ś", "s", "ß", "ss", "ù", "u", "ú", "u", "û", "u", "ü", "u",
	"ý", "y", "ź", "z", "ż", "z",
)

// slugify makes a short ASCII URL slug; it returns "" for non-Latin headlines.
func slugify(s string) string {
	s = asciiFold.Replace(strings.ToLower(s))

	var b strings.Builder

	dash := true

	for _, ch := range s {
		switch {
		case ch >= 'a' && ch <= 'z', ch >= '0' && ch <= '9':
			b.WriteRune(ch)

			dash = false
		case !dash:
			b.WriteByte('-')

			dash = true
		}
	}

	out := strings.Trim(b.String(), "-")
	if len(out) > 60 {
		out = strings.Trim(out[:60], "-")
	}

	return out
}
