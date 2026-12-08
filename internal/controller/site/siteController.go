package site

import (
	"bytes"
	"embed"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"

	htmltemplate "html/template"
	texttemplate "text/template"

	app_config "github.com/greencoda/sample-news-site-generator/internal/config/app"
	site_config "github.com/greencoda/sample-news-site-generator/internal/config/site"
	"github.com/greencoda/sample-news-site-generator/internal/service/geo"
	"github.com/greencoda/sample-news-site-generator/internal/service/image"
	"github.com/greencoda/sample-news-site-generator/internal/service/lexicon"
	"github.com/greencoda/sample-news-site-generator/internal/service/rng"
	site_service "github.com/greencoda/sample-news-site-generator/internal/service/site"
)

//go:embed templates/*
var embeddedTemplates embed.FS

// templateFS is a variable so tests can feed broken templates to NewController.
var templateFS fs.FS = embeddedTemplates

// Image renderers are variables so tests can exercise the encoding error path,
// which real rendering never hits.
var (
	renderPNG  = image.PNG
	renderJPEG = image.JPEG
)

var (
	slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)
	seedPattern = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)
)

const (
	htmlCacheControl  = "public, max-age=300"
	assetCacheControl = "public, max-age=86400"
	imageCacheControl = "public, max-age=31536000, immutable"
)

type Controller struct {
	service site_service.IService
	config  *site_config.Config
	imageID string

	pages map[string]*htmltemplate.Template
	index *htmltemplate.Template
	css   *texttemplate.Template
}

type ControllerParams struct {
	fx.In

	Service site_service.IService
	Config  *site_config.Config
	App     *app_config.Config
}

func NewController(params ControllerParams) (*Controller, error) {
	c := &Controller{
		service: params.Service,
		config:  params.Config,
		imageID: params.App.ImageID,
		pages:   map[string]*htmltemplate.Template{},
	}

	for _, name := range []string{"home", "list", "article", "page", "notfound"} {
		t, err := htmltemplate.ParseFS(templateFS, "templates/layout.gohtml", "templates/"+name+".gohtml")
		if err != nil {
			return nil, fmt.Errorf("parsing template %s: %w", name, err)
		}

		c.pages[name] = t
	}

	var err error

	if c.index, err = htmltemplate.ParseFS(templateFS, "templates/index.gohtml"); err != nil {
		return nil, fmt.Errorf("parsing index template: %w", err)
	}

	if c.css, err = texttemplate.ParseFS(templateFS, "templates/style.css.gotmpl"); err != nil {
		return nil, fmt.Errorf("parsing stylesheet template: %w", err)
	}

	return c, nil
}

// languageNames are the languages a site can be written in, by their own name.
var languageNames = []struct{ Code, Name, English string }{
	{"en", "English", "English"}, {"de", "Deutsch", "German"}, {"fr", "Français", "French"}, {"es", "Español", "Spanish"},
	{"it", "Italiano", "Italian"}, {"nl", "Nederlands", "Dutch"}, {"pl", "Polski", "Polish"}, {"sv", "Svenska", "Swedish"},
	{"pt", "Português", "Portuguese"}, {"zh", "中文", "Chinese"}, {"hi", "हिन्दी", "Hindi"}, {"ja", "日本語", "Japanese"},
	{"ru", "Русский", "Russian"}, {"ko", "한국어", "Korean"},
}

// languageLabel is "Deutsch (German)": the language's own name plus the English one.
func languageLabel(name, english string) string {
	if name == english {
		return name
	}

	return name + " (" + english + ")"
}

var structureNames = map[string]string{
	site_service.StructureSingle: "Single section: one \"News\" stream",
	site_service.StructurePress:  "Single section: company press releases",
	site_service.StructureMulti:  "Multiple sections",
	site_service.StructureNested: "Nested sections (sections with subsections)",
}

var frequencyNames = map[string]string{
	site_service.FrequencyMulti:    "Several articles a day",
	site_service.FrequencyDaily:    "One article every day",
	site_service.FrequencyWeekdays: "Weekdays only (1-3 a day)",
	site_service.FrequencyWeekly:   "One article a week",
	site_service.FrequencyMonthly:  "One article a month",
}

type option struct{ Value, Label string }

// configurator is the data of the landing page.
func configurator() map[string]any {
	var countries, langs, dates, structures, frequencies []option

	for _, c := range geo.Countries() {
		countries = append(countries, option{strings.ToLower(c.Code), c.Name})
	}

	sort.Slice(countries, func(i, j int) bool { return countries[i].Label < countries[j].Label })

	for _, l := range languageNames {
		langs = append(langs, option{l.Code, languageLabel(l.Name, l.English)})
	}

	sample := time.Now()
	for _, d := range site_service.DateLayouts {
		dates = append(dates, option{d.ID, sample.Format(d.Layout)})
	}

	for _, s := range site_service.Structures {
		structures = append(structures, option{s, structureNames[s]})
	}

	for _, f := range site_service.Frequencies {
		frequencies = append(frequencies, option{f, frequencyNames[f]})
	}

	return map[string]any{
		"Countries": countries, "Languages": langs, "Dates": dates,
		"Structures": structures, "Frequencies": frequencies,
		"CodeSpace": site_service.Space(), "CodeLen": site_service.CodeLen, "MaxSlug": site_service.MaxSlug,
	}
}

// Index serves the landing page at "/": a configurator for test sources.
func (c *Controller) Index(ctx *gin.Context) {
	var buf bytes.Buffer

	data := configurator()
	data["ImageID"] = c.imageID

	if err := c.index.Execute(&buf, data); err != nil {
		ctx.Status(http.StatusInternalServerError)

		return
	}

	ctx.Data(http.StatusOK, "text/html; charset=utf-8", buf.Bytes())
}

// Generate redirects /_new?name=..&country=..&lang=..&date=..&structure=.. to
// the matching site. It is the no-JavaScript twin of the configurator and a
// handy entry point for scripts; empty parameters mean "let the site decide".
func (c *Controller) Generate(ctx *gin.Context) {
	q := ctx.Request.URL.Query()
	opts := site_service.Options{
		Country:   strings.ToLower(q.Get("country")),
		Lang:      strings.ToLower(q.Get("lang")),
		Date:      strings.ToLower(q.Get("date")),
		Structure: strings.ToLower(q.Get("structure")),
		Frequency: strings.ToLower(q.Get("freq")),
		JS:        slices.Contains([]string{"1", "true", "on", "yes"}, strings.ToLower(q.Get("js"))),
	}

	slug, err := opts.Slug(q.Get("name"))
	if err != nil {
		ctx.String(http.StatusBadRequest, err.Error())

		return
	}

	ctx.Redirect(http.StatusFound, "/"+slug)
}

// Handler serves everything below /:site.
func (c *Controller) Handler(ctx *gin.Context) {
	slug := strings.ToLower(ctx.Param("site"))
	if !slugPattern.MatchString(slug) {
		ctx.String(http.StatusNotFound, "not found")

		return
	}

	p := c.service.Profile(slug)
	rest := strings.Trim(ctx.Param("path"), "/")
	segs := strings.Split(rest, "/")

	rq := &request{c: c, ctx: ctx, p: p, base: "/" + slug, origin: origin(ctx)}

	switch {
	case rest == "":
		rq.home()
	case segs[0] == "_assets" && len(segs) == 2:
		rq.asset(segs[1])
	case segs[0] == "_img" && len(segs) == 3:
		rq.image(segs[1], segs[2])
	case rest == "feed.xml":
		rq.feed()
	case rest == "sitemap.xml":
		rq.sitemap()
	case rest == "robots.txt":
		ctx.String(http.StatusOK, "User-agent: *\nAllow: /\nSitemap: %s%s/sitemap.xml\n", rq.origin, rq.base)
	default:
		rq.route(rest, segs)
	}
}

// ---- per request ----------------------------------------------------------

type request struct {
	c      *Controller
	ctx    *gin.Context
	p      *site_service.Profile
	base   string
	origin string
}

type view struct {
	P           *site_service.Profile
	Base        string
	Title       string
	Description string
	Year        int
	Today       string
	Ticker      []card
	OGImage     string
	JSONLD      htmltemplate.JS

	Heading string
	Cards   []card
	Crumbs  []crumb
	SubNav  []subNavItem

	Article *site_service.Article
	CatURL  string
	HeroImg string
	ISO     string
	// DateLabel is shared by the article view (card has its own).
	DateLabel string
	Related   []card

	Page *site_service.PageContent
	Tel  string

	PageNo, Pages    int
	HasPrev, HasNext bool
	PrevURL, NextURL string
}

func (v view) T(key string) string { return v.P.Lang.T(key) }

// SectionURL and PageURL build site URLs in the site's own URL scheme.
func (v view) SectionURL(key string) string { return v.Base + v.P.SectionPath(key) }
func (v view) PageURL(slug string) string   { return v.Base + v.P.PagePath(slug) }

type crumb struct {
	Label, URL string // URL is empty for the current page
}

type subNavItem struct {
	Label, URL string
	Active     bool
}

// Subs lists the subsections of a top-level section (templates: dropdown nav).
func (v view) Subs(key string) []site_service.Category { return v.P.Subs[key] }

type card struct {
	Item      site_service.ArticleMeta
	URL       string
	CatURL    string
	Img       string
	ISO       string
	DateLabel string
	Lead      bool
	lang      *lexicon.Lang
}

func (c card) T(key string) string { return c.lang.T(key) }

func (r *request) newView(title, description string) *view {
	today := r.c.service.Today(r.p)

	v := &view{
		P: r.p, Base: r.base, Title: title + " – " + r.p.Name, Description: description,
		Year: today.Year(), Today: today.Format(r.p.DateFmt),
	}

	if r.p.Theme.Ticker {
		items, _ := r.c.service.Latest(r.p, "", 0, 5)
		v.Ticker = r.cards(items, false)
	}

	return v
}

func (r *request) cards(items []site_service.ArticleMeta, lead bool) []card {
	out := make([]card, len(items))
	for i, m := range items {
		out[i] = card{
			Item:      m,
			URL:       r.articleURL(m),
			CatURL:    r.base + r.p.SectionPath(m.Section()),
			Img:       r.base + "/_img/article/" + m.ID + "." + r.p.URLs.ImageExt,
			ISO:       m.Published.Format(time.RFC3339),
			DateLabel: m.Published.Format(r.p.DateFmt),
			Lead:      lead && i == 0,
			lang:      r.p.Lang,
		}
	}

	return out
}

func (r *request) articleURL(m site_service.ArticleMeta) string {
	return r.base + r.p.ArticlePath(m)
}

func (r *request) render(status int, name string, v *view) {
	var buf bytes.Buffer

	if err := r.c.pages[name].ExecuteTemplate(&buf, "layout", v); err != nil {
		r.ctx.String(http.StatusInternalServerError, "render error")

		return
	}

	body := buf.Bytes()

	// JavaScript-only sites answer a plain request with an empty shell. The
	// shell asks for the same URL again, marked as a content request.
	if r.p.JSRequired {
		r.ctx.Header("Vary", renderHeader)

		if r.ctx.GetHeader(renderHeader) != renderContent {
			body = r.shell()
		}
	}

	r.ctx.Header("Cache-Control", htmlCacheControl)
	r.ctx.Header("Content-Language", r.p.HTMLLang)
	r.ctx.Data(status, "text/html; charset=utf-8", body)
}

// Content requests of JavaScript-only sites carry this header.
const (
	renderHeader  = "X-Render"
	renderContent = "content"
)

var shellTemplate = htmltemplate.Must(htmltemplate.New("shell").Parse(`<!DOCTYPE html>
<html lang="{{.Lang}}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Name}}</title></head>
<body><noscript>{{.NoScript}}</noscript>
<script>
fetch(location.href, {headers: {"{{.Header}}": "{{.Content}}"}, credentials: "same-origin"})
  .then(function (res) { return res.text(); })
  .then(function (html) {
    var doc = new DOMParser().parseFromString(html, "text/html");
    document.documentElement.lang = doc.documentElement.lang;
    document.title = doc.title;
    document.head.replaceChildren.apply(document.head, Array.prototype.map.call(doc.head.childNodes, function (n) { return document.importNode(n, true); }));
    document.body.className = doc.body.className;
    document.body.replaceChildren.apply(document.body, Array.prototype.map.call(doc.body.childNodes, function (n) { return document.importNode(n, true); }));
  })
  .catch(function () { document.body.textContent = "Failed to load."; });
</script></body></html>`))

// shell is the content-less page a JavaScript-only site serves first.
func (r *request) shell() []byte {
	var buf bytes.Buffer

	_ = shellTemplate.Execute(&buf, map[string]string{
		"Lang": r.p.HTMLLang, "Name": r.p.Name, "NoScript": r.p.Lang.T("js_required"),
		"Header": renderHeader, "Content": renderContent,
	})

	return buf.Bytes()
}

func (r *request) notFound() {
	r.render(http.StatusNotFound, "notfound", r.newView(r.p.Lang.T("not_found"), ""))
}

func (r *request) home() {
	items, _ := r.c.service.Latest(r.p, "", 0, r.c.config.ArticlesPerPage)

	v := r.newView(r.p.Name, "")
	v.Title = r.p.Name
	v.Cards = r.cards(items, true)
	v.JSONLD = r.orgJSONLD()

	r.render(http.StatusOK, "home", v)
}

func (r *request) list(category, heading string) {
	per := r.c.config.ArticlesPerPage

	pageNo := 1
	if n, err := strconv.Atoi(r.ctx.Query("page")); err == nil && n > 1 {
		pageNo = n
	}

	items, total := r.c.service.Latest(r.p, category, (pageNo-1)*per, per)
	pages := max(1, (total+per-1)/per)

	if pageNo > pages {
		r.notFound()

		return
	}

	self := r.base + "/news"
	if category != "" {
		self = r.base + r.p.SectionPath(category)
	}

	sep := "?"
	if strings.Contains(self, "?") {
		sep = "&"
	}

	v := r.newView(heading, "")
	v.Heading = heading
	v.Cards = r.cards(items, false)

	if cat, ok := r.p.HasSection(category); ok {
		v.Crumbs = r.sectionCrumbs(cat)
		v.SubNav = r.subNav(cat)
	}
	v.PageNo, v.Pages = pageNo, pages
	v.HasPrev, v.HasNext = pageNo > 1, pageNo < pages
	v.PrevURL = self + sep + "page=" + strconv.Itoa(pageNo-1)
	v.NextURL = self + sep + "page=" + strconv.Itoa(pageNo+1)

	r.render(http.StatusOK, "list", v)
}

func (r *request) article(a *site_service.Article) {
	if r.redirectIfNotCanonical(r.p.ArticlePath(a.ArticleMeta)) {
		return
	}

	hero := r.base + "/_img/article/" + a.ID
	v := r.newView(a.Headline, a.Summary)
	v.Article = a
	v.CatURL = r.base + r.p.SectionPath(a.Section())
	v.Crumbs = r.crumbs(a.Category, a.Sub)
	v.HeroImg = hero + "." + r.p.URLs.ImageExt
	v.OGImage = r.origin + hero + "." + r.p.URLs.ImageExt
	v.ISO = a.Published.Format(time.RFC3339)
	v.DateLabel = a.Published.Format(r.p.DateFmt)
	v.Related = r.cards(r.c.service.Related(r.p, a, 3), false)
	v.JSONLD = r.articleJSONLD(a, v.OGImage)

	r.render(http.StatusOK, "article", v)
}

func (r *request) page(slug string) {
	content, ok := r.c.service.Page(r.p, slug)
	if !ok {
		r.notFound()

		return
	}

	desc := ""
	if len(content.Paragraphs) > 0 {
		desc = content.Paragraphs[0]
	}

	v := r.newView(content.Title, desc)
	v.Page = content

	if content.Contact != nil {
		v.Tel = strings.Map(func(ch rune) rune {
			if unicode.IsDigit(ch) || ch == '+' {
				return ch
			}

			return -1
		}, content.Contact.Phone)
		v.JSONLD = r.orgJSONLD()
	}

	r.render(http.StatusOK, "page", v)
}

// ---- assets & images ------------------------------------------------------

func (r *request) asset(name string) {
	switch name {
	case "style.css":
		var buf bytes.Buffer
		if err := r.c.css.Execute(&buf, r.p); err != nil {
			r.ctx.Status(http.StatusInternalServerError)

			return
		}

		r.ctx.Header("Cache-Control", assetCacheControl)
		r.ctx.Data(http.StatusOK, "text/css; charset=utf-8", buf.Bytes())
	case "logo.svg":
		initial, _ := firstRune(r.p.Name)
		font := logoFontFor(r.p.Seed)
		svg := fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" rx="%d" fill="hsl(%d 65%% 40%%)"/>`+
				`<text x="32" y="45" font-size="38" font-family="%s" font-weight="%d" text-anchor="middle" fill="#fff">%s</text></svg>`,
			r.p.Theme.Radius+4, r.p.Theme.Hue, html.EscapeString(logoStack(r.p.Lang.Code, font)), font.Weight, html.EscapeString(initial),
		)

		r.ctx.Header("Cache-Control", assetCacheControl)
		r.ctx.Data(http.StatusOK, "image/svg+xml", []byte(svg))
	default:
		r.notFound()
	}
}

// logoFont is one typeface choice for the favicon's initial. Families are
// stacks of widely installed fonts, ending in a generic family, so every
// platform renders something close to the intended look.
type logoFont struct {
	Family string
	Weight int
}

var logoFonts = []logoFont{
	{"Georgia,'Times New Roman',serif", 700},
	{"'Times New Roman',Times,serif", 700},
	{"Palatino,'Palatino Linotype','Book Antiqua',serif", 700},
	{"Garamond,'EB Garamond','Times New Roman',serif", 700},
	{"Baskerville,'Baskerville Old Face',Georgia,serif", 700},
	{"Didot,'Bodoni MT','Playfair Display',serif", 700},
	{"Rockwell,'Roboto Slab','Courier New',serif", 700},
	{"'Courier New',Courier,monospace", 700},
	{"Impact,'Arial Narrow Bold','Haettenschweiler',sans-serif", 400},
	{"'Arial Black','Arial Bold',Gadget,sans-serif", 900},
	{"Helvetica,Arial,sans-serif", 700},
	{"Verdana,Geneva,sans-serif", 700},
	{"Tahoma,Geneva,Verdana,sans-serif", 700},
	{"'Trebuchet MS','Lucida Grande',sans-serif", 700},
	{"'Gill Sans','Gill Sans MT',Calibri,sans-serif", 600},
	{"Futura,'Century Gothic','Avenir Next',sans-serif", 700},
	{"'Lucida Console','Lucida Sans Typewriter',Monaco,monospace", 700},
	{"system-ui,-apple-system,'Segoe UI',sans-serif", 800},
}

// scriptFonts are installed fonts that can draw the initial of a site whose name
// is written in a non-Latin script. They come first in the font stack, because
// the Latin typefaces of logoFonts have no glyphs for it.
var scriptFonts = map[string]string{
	"ja": "'Hiragino Sans','Hiragino Kaku Gothic ProN','Yu Gothic',Meiryo,'Noto Sans JP'",
	"zh": "'PingFang SC','Microsoft YaHei','Noto Sans SC','Noto Sans CJK SC'",
	"hi": "'Kohinoor Devanagari','Nirmala UI','Noto Sans Devanagari',Mangal",
	"ko": "'Apple SD Gothic Neo','Malgun Gothic','Noto Sans KR'",
}

// logoStack is the font-family of a site's favicon.
func logoStack(lang string, f logoFont) string {
	if script, ok := scriptFonts[lang]; ok {
		return script + "," + f.Family
	}

	return f.Family
}

// logoFontFor picks the favicon typeface of a site; like everything else it is a
// pure function of the site seed.
func logoFontFor(seed string) logoFont {
	return rng.Pick(rng.New("logo-font", seed), logoFonts)
}

// image serves /_img/<kind>/<seed>.<ext>. png and jpg are illustrated scenes
// (an article's scene matches its category); svg is the light abstract variant.
func (r *request) image(kind, file string) {
	seed, ext, found := strings.Cut(file, ".")
	if !found || !seedPattern.MatchString(seed) || (kind != "article" && kind != "gallery" && kind != "avatar") {
		r.notFound()

		return
	}

	// The slug is part of the seed so two sites never share artwork.
	imgSeed := r.p.Seed + "/" + kind + "/" + seed
	hue := r.p.Theme.Hue

	var (
		data        []byte
		contentType string
		err         error
	)

	switch ext {
	case "svg":
		data, contentType = image.SVG(hue, kind, imgSeed), "image/svg+xml"
	case "png":
		data, err = renderPNG(image.Spec{Scene: r.scene(kind, seed), Hue: hue, Seed: imgSeed})
		contentType = "image/png"
	case "jpg", "jpeg":
		data, err = renderJPEG(image.Spec{Scene: r.scene(kind, seed), Hue: hue, Seed: imgSeed})
		contentType = "image/jpeg"
	default:
		r.notFound()

		return
	}

	if err != nil {
		r.ctx.Status(http.StatusInternalServerError)

		return
	}

	r.ctx.Header("Cache-Control", imageCacheControl)
	r.ctx.Data(http.StatusOK, contentType, data)
}

// scene picks the illustration of an image.
func (r *request) scene(kind, seed string) string {
	switch kind {
	case "avatar":
		return image.ScenePortrait
	case "article":
		if cat, ok := r.c.service.ArticleCategory(r.p, seed); ok && !r.p.Flat() {
			return cat.Key
		}
	}

	return rng.Pick(rng.New(r.p.Seed, "scene", seed), image.CategoryScenes)
}

// ---- feeds ----------------------------------------------------------------

type rssFeed struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Channel struct {
		Title         string    `xml:"title"`
		Link          string    `xml:"link"`
		Description   string    `xml:"description"`
		Language      string    `xml:"language"`
		LastBuildDate string    `xml:"lastBuildDate"`
		Items         []rssItem `xml:"item"`
	} `xml:"channel"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate"`
	Category    string `xml:"category"`
	Author      string `xml:"author"`
	Description string `xml:"description"`
}

func (r *request) feed() {
	items, _ := r.c.service.Latest(r.p, "", 0, r.c.config.FeedSize)

	var f rssFeed

	f.Version = "2.0"
	f.Channel.Title = r.p.Name
	f.Channel.Link = r.origin + r.base + "/"
	f.Channel.Description = r.p.Lang.Fmt("about_intro", "name", r.p.Name, "city", r.p.CityName(), "country", r.p.CountryName())
	f.Channel.Language = r.p.HTMLLang
	f.Channel.LastBuildDate = time.Now().In(r.p.Loc).Format(time.RFC1123Z)

	for _, m := range items {
		f.Channel.Items = append(f.Channel.Items, rssItem{
			Title: m.Headline, Link: r.origin + r.articleURL(m), GUID: r.origin + r.articleURL(m),
			PubDate: m.Published.Format(time.RFC1123Z), Category: m.SectionLabel(),
			Author: m.Author, Description: m.Summary,
		})
	}

	r.writeXML("application/rss+xml; charset=utf-8", f)
}

type urlSet struct {
	XMLName xml.Name `xml:"urlset"`
	XMLNS   string   `xml:"xmlns,attr"`
	URLs    []sitemapURL
}

type sitemapURL struct {
	XMLName xml.Name `xml:"url"`
	Loc     string   `xml:"loc"`
	LastMod string   `xml:"lastmod,omitempty"`
}

func (r *request) sitemap() {
	set := urlSet{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	add := func(path, lastMod string) {
		set.URLs = append(set.URLs, sitemapURL{Loc: r.origin + path, LastMod: lastMod})
	}

	today := r.c.service.Today(r.p).Format("2006-01-02")

	add(r.base+"/", today)
	add(r.base+"/news", today)

	for _, cat := range r.p.Categories {
		add(r.base+r.p.SectionPath(cat.Key), today)

		for _, sub := range r.p.Subs[cat.Key] {
			add(r.base+r.p.SectionPath(sub.Path()), today)
		}
	}

	for _, pg := range r.p.Pages {
		add(r.base+r.p.PagePath(pg.Slug), "")
	}

	for _, m := range r.c.service.All(r.p) {
		add(r.articleURL(m), m.Published.Format(time.RFC3339))
	}

	r.writeXML("application/xml; charset=utf-8", set)
}

func (r *request) writeXML(contentType string, v any) {
	out, err := xml.MarshalIndent(v, "", "  ")
	if err != nil {
		r.ctx.Status(http.StatusInternalServerError)

		return
	}

	r.ctx.Header("Cache-Control", htmlCacheControl)
	r.ctx.Data(http.StatusOK, contentType, append([]byte(xml.Header), out...))
}

// ---- structured data ------------------------------------------------------

func (r *request) org() map[string]any {
	return map[string]any{
		"@type": "NewsMediaOrganization",
		"name":  r.p.Name,
		"url":   r.origin + r.base + "/",
		"address": map[string]any{
			"@type":           "PostalAddress",
			"streetAddress":   r.p.Address.Line,
			"addressLocality": r.p.CityName(),
			"addressCountry":  r.p.Country.Code,
		},
		"telephone":    r.p.Phone,
		"email":        r.p.Email,
		"foundingDate": strconv.Itoa(r.p.Founded),
	}
}

func (r *request) orgJSONLD() htmltemplate.JS {
	doc := r.org()
	doc["@context"] = "https://schema.org"

	return mustJSON(doc)
}

func (r *request) articleJSONLD(a *site_service.Article, imageURL string) htmltemplate.JS {
	publisher := r.org()

	return mustJSON(map[string]any{
		"@context":         "https://schema.org",
		"@type":            "NewsArticle",
		"headline":         a.Headline,
		"description":      a.Summary,
		"datePublished":    a.Published.Format(time.RFC3339),
		"dateModified":     a.Published.Format(time.RFC3339),
		"articleSection":   a.SectionLabel(),
		"inLanguage":       r.p.HTMLLang,
		"keywords":         strings.Join(a.Tags, ", "),
		"image":            []string{imageURL},
		"author":           map[string]any{"@type": "Person", "name": a.Author},
		"publisher":        publisher,
		"mainEntityOfPage": r.origin + r.articleURL(a.ArticleMeta),
	})
}

func mustJSON(v any) htmltemplate.JS {
	out, err := json.Marshal(v)
	if err != nil {
		return ""
	}

	return htmltemplate.JS(out)
}

// ---- helpers --------------------------------------------------------------

// parseArticleSegment parses "2026-03-12-3-some-headline" into ("2026-03-12", 3).
func parseArticleSegment(s string) (string, int, bool) {
	if len(s) < 12 || s[10] != '-' {
		return "", 0, false
	}

	rest := s[11:]
	if i := strings.IndexByte(rest, '-'); i >= 0 {
		rest = rest[:i]
	}

	n, err := strconv.Atoi(rest)
	if err != nil || n < 1 {
		return "", 0, false
	}

	return s[:10], n, true
}

func firstRune(s string) (string, bool) {
	for _, ch := range s {
		return strings.ToUpper(string(ch)), true
	}

	return "N", false
}

func origin(ctx *gin.Context) string {
	scheme := "http"
	if proto := ctx.GetHeader("X-Forwarded-Proto"); proto != "" {
		scheme = strings.Split(proto, ",")[0]
	} else if ctx.Request.TLS != nil {
		scheme = "https"
	}

	return scheme + "://" + ctx.Request.Host
}

// crumbs is the trail above an article: Home > World > Europe.
func (r *request) crumbs(cat, sub site_service.Category) []crumb {
	out := []crumb{{Label: r.p.Lang.T("home"), URL: r.base + "/"}, {Label: cat.Label, URL: r.base + r.p.SectionPath(cat.Key)}}

	if sub.Key != "" {
		out = append(out, crumb{Label: sub.Label, URL: r.base + r.p.SectionPath(sub.Path())})
	}

	return out
}

// sectionCrumbs is the trail above a section page; the current section is plain text.
func (r *request) sectionCrumbs(cat site_service.Category) []crumb {
	out := []crumb{{Label: r.p.Lang.T("home"), URL: r.base + "/"}}

	if cat.Parent == "" {
		return append(out, crumb{Label: cat.Label})
	}

	parent, _ := r.p.HasCategory(cat.Parent)

	return append(out, crumb{Label: parent.Label, URL: r.base + r.p.SectionPath(parent.Key)}, crumb{Label: cat.Label})
}

// subNav lists "All" plus the sibling subsections on a section page.
func (r *request) subNav(cat site_service.Category) []subNavItem {
	parentKey := cat.Key
	if cat.Parent != "" {
		parentKey = cat.Parent
	}

	subs := r.p.Subs[parentKey]
	if len(subs) == 0 {
		return nil
	}

	out := []subNavItem{{Label: r.p.Lang.T("news"), URL: r.base + r.p.SectionPath(parentKey), Active: cat.Parent == ""}}

	for _, sub := range subs {
		out = append(out, subNavItem{Label: sub.Label, URL: r.base + r.p.SectionPath(sub.Path()), Active: sub.Key == cat.Key && cat.Parent != ""})
	}

	return out
}
