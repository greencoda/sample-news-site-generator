package site

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	site_service "github.com/greencoda/sample-news-site-generator/internal/service/site"
)

// route resolves everything that is not a fixed asset path. Each site has its
// own URL scheme (see site.URLScheme), but every scheme's URLs are accepted
// on every site and redirected (301) to the site's canonical form, so old or
// "wrong" URLs keep working.
func (r *request) route(rest string, segs []string) {
	q := r.ctx.Request.URL.Query()

	if site_service.TrimExt(rest) == "news" {
		if cat, ok := r.sectionFromQuery(q); ok {
			r.section(cat)

			return
		}

		// A section parameter that names no section is an error, not "all news".
		for _, name := range site_service.SectionParams {
			if q.Get(name) != "" {
				r.notFound()

				return
			}
		}

		r.list("", r.p.Lang.T("news"))

		return
	}

	if a, ok := r.resolveArticle(segs, q); ok {
		r.article(a)

		return
	}

	if cat, ok := r.resolveSection(segs); ok {
		r.section(cat)

		return
	}

	if len(segs) == 1 {
		slug := site_service.TrimExt(segs[0])
		if _, ok := r.p.HasPage(slug); ok {
			if !r.redirectIfNotCanonical(r.p.PagePath(slug)) {
				r.page(slug)
			}

			return
		}
	}

	r.notFound()
}

func (r *request) section(cat site_service.Category) {
	if r.redirectIfNotCanonical(r.p.SectionPath(cat.Path())) {
		return
	}

	r.list(cat.Path(), cat.Label)
}

func (r *request) sectionFromQuery(q url.Values) (site_service.Category, bool) {
	for _, name := range site_service.SectionParams {
		if cat, ok := r.p.HasSection(strings.Trim(q.Get(name), "/")); ok {
			return cat, true
		}
	}

	return site_service.Category{}, false
}

// sectionPath turns leading URL segments into a section path, ignoring a
// trailing .html: ["world", "europe.html"] -> "world/europe".
func sectionPath(segs []string) string {
	out := make([]string, len(segs))
	copy(out, segs)
	out[len(out)-1] = site_service.TrimExt(out[len(out)-1])

	return strings.Join(out, "/")
}

// resolveSection understands /world, /world/europe, /section/world and
// /section/world/europe (any prefix), with an optional extension.
func (r *request) resolveSection(segs []string) (site_service.Category, bool) {
	if len(segs) > 1 && slices.Contains(site_service.SectionPrefixes, segs[0]) {
		segs = segs[1:]
	}

	if len(segs) > 2 {
		return site_service.Category{}, false
	}

	return r.p.HasSection(sectionPath(segs))
}

// resolveArticle understands every article URL kind, flat or nested.
func (r *request) resolveArticle(segs []string, q url.Values) (*site_service.Article, bool) {
	svc, p := r.c.service, r.p
	n := len(segs)
	last := site_service.TrimExt(segs[n-1])

	// /article?articleID=123
	if n == 1 && slices.Contains(site_service.Endpoints, segs[0]) {
		for _, name := range site_service.IDParams {
			if id, ok := atoi(q.Get(name)); ok {
				return svc.ArticleByID(p, id)
			}
		}

		return nil, false
	}

	// [/section[/sub]]/2026/12/03/slug
	if n >= 4 && isDigits(segs[n-4], 4) && isDigits(segs[n-3], 2) && isDigits(segs[n-2], 2) {
		if n > 4 {
			if _, ok := p.HasSection(strings.Join(segs[:n-4], "/")); !ok {
				return nil, false
			}
		}

		return svc.ArticleBySlug(p, segs[n-4]+"-"+segs[n-3]+"-"+segs[n-2], last)
	}

	// /article/123
	if n == 2 && slices.Contains(site_service.ArticlePrefixes, segs[0]) {
		if id, ok := atoi(last); ok {
			return svc.ArticleByID(p, id)
		}

		return nil, false
	}

	// /section[/sub]/<last>
	if n < 2 || n > 3 {
		return nil, false
	}

	if _, ok := p.HasSection(strings.Join(segs[:n-1], "/")); !ok {
		return nil, false
	}

	// .../2026-12-03-2-slug
	if date, num, ok := parseArticleSegment(last); ok {
		return svc.Article(p, date, num)
	}

	// .../123-slug and .../123
	idPart, _, _ := strings.Cut(last, "-")
	if id, ok := atoi(idPart); ok {
		return svc.ArticleByID(p, id)
	}

	return nil, false
}

// redirectIfNotCanonical 301s to the site's own URL form. Query strings are
// only compared when the canonical URL has one (extra tracking params on
// path-style URLs are tolerated).
func (r *request) redirectIfNotCanonical(canonical string) bool {
	canonicalPath, canonicalQuery, _ := strings.Cut(canonical, "?")
	u := r.ctx.Request.URL

	if strings.TrimRight(u.Path, "/") == r.base+canonicalPath && (canonicalQuery == "" || u.RawQuery == canonicalQuery) {
		return false
	}

	target := r.base + canonical

	if page := u.Query().Get("page"); page != "" {
		sep := "?"
		if strings.Contains(target, "?") {
			sep = "&"
		}

		target += sep + "page=" + url.QueryEscape(page)
	}

	r.ctx.Redirect(http.StatusMovedPermanently, target)

	return true
}

func isDigits(s string, length int) bool {
	if len(s) != length {
		return false
	}

	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return false
		}
	}

	return true
}

func atoi(s string) (int, bool) {
	if s == "" || len(s) > 12 {
		return 0, false
	}

	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0, false
		}
	}

	n, err := strconv.Atoi(s)

	return n, err == nil
}
