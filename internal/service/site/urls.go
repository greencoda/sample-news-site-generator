package site

import (
	"strconv"
	"strings"
	"time"

	"github.com/greencoda/sample-news-site-generator/internal/service/rng"
)

// Article URL kinds.
const (
	ArticleCatDateSlug = "cat-date-slug" // /world/2026-12-03-2-some-headline
	ArticleCatDatePath = "cat-datepath"  // /world/2026/12/03/some-headline
	ArticleDatePath    = "datepath"      // /2026/12/03/some-headline
	ArticleID          = "id"            // /article/1234567
	ArticleCatIDSlug   = "cat-id-slug"   // /world/1234567-some-headline
	ArticleCatID       = "cat-id"        // /world/1234567
	ArticleQuery       = "query"         // /article?articleID=1234567
)

// URLScheme is the per-site shape of its URLs. Like everything else it is a
// pure function of the slug.
type URLScheme struct {
	SectionPrefix string // "" (bare), section, category, topics, channel, c
	SectionQuery  bool   // sections as /news?<SectionParam>=<key>
	SectionParam  string

	Article       string // one of the Article* kinds
	ArticlePrefix string // for ArticleID: article, story, post, ...
	Endpoint      string // for ArticleQuery: article, story.php, ...
	IDParam       string // for ArticleQuery: articleID, id, p, ...

	Ext string // "", ".html" or ".htm" for path-style URLs

	ImageExt string // png | jpg: format of the images referenced by pages (all formats are served)
}

var (
	// SectionPrefixes, ArticlePrefixes, Endpoints, SectionParams and IDParams
	// are every value a scheme can take; the controller accepts all of them
	// (and redirects to the site's own scheme).
	SectionPrefixes = []string{"section", "category", "topics", "channel", "c"}
	ArticlePrefixes = []string{"article", "story", "post", "a", "read", "view", "item"}
	Endpoints       = []string{"article", "story", "view", "article.php", "index.php", "read.aspx", "post"}
	SectionParams   = []string{"section", "category", "cat", "topic"}
	IDParams        = []string{"articleID", "id", "p", "storyId", "aid", "articleId"}
)

// buildURLs only ever appends draws after everything else in buildProfile.
func buildURLs(r *rng.Source, p *Profile) {
	u := URLScheme{}

	u.SectionPrefix = []string{"", "section", "category", "topics", "channel", "c"}[r.Weighted([]int{40, 22, 14, 8, 6, 4})]
	u.SectionQuery = r.Chance(0.1)
	u.SectionParam = rng.Pick(r, SectionParams)

	u.Article = []string{
		ArticleCatDateSlug, ArticleCatDatePath, ArticleDatePath, ArticleID, ArticleCatIDSlug, ArticleCatID, ArticleQuery,
	}[r.Weighted([]int{20, 14, 14, 14, 14, 6, 18})]
	u.ArticlePrefix = rng.Pick(r, ArticlePrefixes)
	u.Endpoint = rng.Pick(r, Endpoints)
	u.IDParam = rng.Pick(r, IDParams)

	u.Ext = []string{"", ".html", ".htm"}[r.Weighted([]int{55, 35, 10})]

	p.URLs = u
	p.IDOffset = r.Range(100, 90000) * 100
	p.URLs.ImageExt = []string{"png", "jpg"}[r.Weighted([]int{70, 30})]
}

// ArticleNumericID is the site-specific numeric ID of an article. It encodes
// (day, number) reversibly: offset + unixDay*100 + n.
func (p *Profile) ArticleNumericID(m ArticleMeta) int {
	y, mo, d := m.Date.Date()
	day := int(time.Date(y, mo, d, 0, 0, 0, 0, time.UTC).Unix() / 86400)

	return p.IDOffset + day*100 + m.Number
}

// DecodeArticleID reverses ArticleNumericID into ("2006-01-02", n).
func (p *Profile) DecodeArticleID(id int) (string, int, bool) {
	v := id - p.IDOffset
	if v < 100 {
		return "", 0, false
	}

	n := v % 100
	if n < 1 {
		return "", 0, false
	}

	date := time.Unix(int64(v/100)*86400, 0).UTC().Format(dayKeyLayout)

	return date, n, true
}

// SectionPath is the site-relative URL of a section listing; path is "world"
// or "world/europe" (no page param).
func (p *Profile) SectionPath(path string) string {
	if p.URLs.SectionQuery {
		return "/news?" + p.URLs.SectionParam + "=" + path
	}

	out := "/"
	if p.URLs.SectionPrefix != "" {
		out += p.URLs.SectionPrefix + "/"
	}

	return out + path + p.URLs.Ext
}

// PagePath is the site-relative URL of a static page.
func (p *Profile) PagePath(slug string) string {
	return "/" + slug + p.URLs.Ext
}

// ArticlePath is the site-relative URL of an article (may contain a query).
func (p *Profile) ArticlePath(m ArticleMeta) string {
	u, ext := p.URLs, p.URLs.Ext
	date := m.Date.Format("2006/01/02")
	id := strconv.Itoa(p.ArticleNumericID(m))

	switch u.Article {
	case ArticleCatDatePath:
		return "/" + m.Section() + "/" + date + "/" + m.TitleSlug + ext
	case ArticleDatePath:
		return "/" + date + "/" + m.TitleSlug + ext
	case ArticleID:
		return "/" + u.ArticlePrefix + "/" + id + ext
	case ArticleCatIDSlug:
		return "/" + m.Section() + "/" + id + "-" + m.TitleSlug + ext
	case ArticleCatID:
		return "/" + m.Section() + "/" + id + ext
	case ArticleQuery:
		return "/" + u.Endpoint + "?" + u.IDParam + "=" + id
	default:
		return "/" + m.Section() + "/" + m.ID + "-" + m.TitleSlug + ext
	}
}

// TrimExt removes a trailing .html / .htm.
func TrimExt(s string) string {
	for _, ext := range []string{".html", ".htm"} {
		if strings.HasSuffix(s, ext) {
			return strings.TrimSuffix(s, ext)
		}
	}

	return s
}
