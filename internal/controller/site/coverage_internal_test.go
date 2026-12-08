package site

import (
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gin-gonic/gin"

	htmltemplate "html/template"
	texttemplate "text/template"

	. "github.com/smartystreets/goconvey/convey"

	app_config "github.com/greencoda/sample-news-site-generator/internal/config/app"
	site_config "github.com/greencoda/sample-news-site-generator/internal/config/site"
	"github.com/greencoda/sample-news-site-generator/internal/service/image"
	site_service "github.com/greencoda/sample-news-site-generator/internal/service/site"
)

var (
	covConfig = &site_config.Config{HistoryMonths: 4, MaxArticlesPerDay: 10, ArticlesPerPage: 12, FeedSize: 30}
	covApp    = &app_config.Config{ImageID: "cov-image"}
	covNow    = time.Date(2026, 12, 4, 23, 30, 0, 0, time.UTC)
)

func covService() site_service.IService {
	return site_service.NewServiceWithClock(covConfig, func() time.Time { return covNow })
}

func covRouter(t *testing.T, svc site_service.IService) (*gin.Engine, *Controller) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	ctrl, err := NewController(ControllerParams{Service: svc, Config: covConfig, App: covApp})
	if err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.RedirectTrailingSlash = false
	router.GET("/", ctrl.Index)
	router.GET("/:site", ctrl.Handler)
	router.GET("/:site/*path", ctrl.Handler)

	return router, ctrl
}

func covGet(router *gin.Engine, path string, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)

	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

// pageOnlyMissing makes Page report "not found" for every slug.
type pageOnlyMissing struct{ site_service.IService }

func (pageOnlyMissing) Page(*site_service.Profile, string) (*site_service.PageContent, bool) {
	return nil, false
}

func Test_NewController_TemplateErrors(t *testing.T) {
	Convey("NewController reports templates that fail to parse", t, func() {
		orig := templateFS

		defer func() { templateFS = orig }()

		valid := func(name string) *fstest.MapFile {
			data, err := embeddedTemplates.ReadFile("templates/" + name)
			So(err, ShouldBeNil)

			return &fstest.MapFile{Data: data}
		}

		full := func() fstest.MapFS {
			m := fstest.MapFS{}
			for _, n := range []string{"layout.gohtml", "home.gohtml", "list.gohtml", "article.gohtml", "page.gohtml", "notfound.gohtml", "index.gohtml", "style.css.gotmpl"} {
				m["templates/"+n] = valid(n)
			}

			return m
		}

		Convey("a page template", func() {
			fsys := full()
			delete(fsys, "templates/list.gohtml")
			templateFS = fsys

			_, err := NewController(ControllerParams{Service: covService(), Config: covConfig, App: covApp})
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "parsing template list")
		})

		Convey("the index template", func() {
			fsys := full()
			delete(fsys, "templates/index.gohtml")
			templateFS = fsys

			_, err := NewController(ControllerParams{Service: covService(), Config: covConfig, App: covApp})
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "parsing index template")
		})

		Convey("the stylesheet template", func() {
			fsys := full()
			fsys["templates/style.css.gotmpl"] = &fstest.MapFile{Data: []byte("{{ broken")}
			templateFS = fsys

			_, err := NewController(ControllerParams{Service: covService(), Config: covConfig, App: covApp})
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "parsing stylesheet template")
		})
	})
}

func Test_ExecutionErrors(t *testing.T) {
	Convey("Template execution failures become 500s", t, func() {
		router, ctrl := covRouter(t, covService())

		Convey("on the landing page", func() {
			ctrl.index = htmltemplate.Must(htmltemplate.New("x").Parse(`{{index .Countries 999}}`))

			So(covGet(router, "/").Code, ShouldEqual, http.StatusInternalServerError)
		})

		Convey("on a site page", func() {
			ctrl.pages["home"] = htmltemplate.Must(htmltemplate.New("layout").Parse(`{{index .Cards 99}}`))

			w := covGet(router, "/florist-news")
			So(w.Code, ShouldEqual, http.StatusInternalServerError)
			So(w.Body.String(), ShouldEqual, "render error")
		})

		Convey("on the stylesheet", func() {
			ctrl.css = texttemplate.Must(texttemplate.New("css").Parse(`{{.NoSuchField}}`))

			So(covGet(router, "/florist-news/_assets/style.css").Code, ShouldEqual, http.StatusInternalServerError)
		})

		Convey("when an image cannot be encoded", func() {
			origPNG, origJPEG := renderPNG, renderJPEG

			defer func() { renderPNG, renderJPEG = origPNG, origJPEG }()

			boom := errors.New("boom")
			renderPNG = func(spec image.Spec) ([]byte, error) { return nil, boom }
			renderJPEG = func(spec image.Spec) ([]byte, error) { return nil, boom }

			So(covGet(router, "/florist-news/_img/article/a.png").Code, ShouldEqual, http.StatusInternalServerError)
			So(covGet(router, "/florist-news/_img/article/a.jpg").Code, ShouldEqual, http.StatusInternalServerError)
		})
	})

	Convey("writeXML and mustJSON survive values that cannot be encoded", t, func() {
		gin.SetMode(gin.TestMode)

		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		ctx.Request = httptest.NewRequest(http.MethodGet, "/", nil)

		(&request{ctx: ctx}).writeXML("application/xml", make(chan int))
		So(ctx.Writer.Status(), ShouldEqual, http.StatusInternalServerError)

		So(string(mustJSON(make(chan int))), ShouldEqual, "")
		So(string(mustJSON(map[string]int{"a": 1})), ShouldEqual, `{"a":1}`)
	})
}

func Test_Helpers(t *testing.T) {
	Convey("firstRune falls back for empty names", t, func() {
		got, ok := firstRune("")
		So(got, ShouldEqual, "N")
		So(ok, ShouldBeFalse)

		got, ok = firstRune("élan")
		So(got, ShouldEqual, "É")
		So(ok, ShouldBeTrue)
	})

	Convey("origin honours X-Forwarded-Proto and TLS", t, func() {
		gin.SetMode(gin.TestMode)

		mk := func(setup func(*http.Request)) string {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Request = httptest.NewRequest(http.MethodGet, "http://example.test/", nil)
			setup(ctx.Request)

			return origin(ctx)
		}

		So(mk(func(*http.Request) {}), ShouldEqual, "http://example.test")
		So(mk(func(r *http.Request) { r.Header.Set("X-Forwarded-Proto", "https, http") }), ShouldEqual, "https://example.test")
		So(mk(func(r *http.Request) { r.TLS = &tls.ConnectionState{} }), ShouldEqual, "https://example.test")
	})

	Convey("parseArticleSegment rejects malformed segments", t, func() {
		for _, bad := range []string{"short", "2026-12-03_1-x", "2026-12-03-x-slug", "2026-12-03-0-slug"} {
			_, _, ok := parseArticleSegment(bad)
			So(ok, ShouldBeFalse)
		}

		date, n, ok := parseArticleSegment("2026-12-03-4")
		So(ok, ShouldBeTrue)
		So(date, ShouldEqual, "2026-12-03")
		So(n, ShouldEqual, 4)
	})

	Convey("atoi and isDigits are strict", t, func() {
		_, ok := atoi("")
		So(ok, ShouldBeFalse)

		_, ok = atoi("1234567890123")
		So(ok, ShouldBeFalse)

		_, ok = atoi("12x")
		So(ok, ShouldBeFalse)

		n, ok := atoi("42")
		So(ok, ShouldBeTrue)
		So(n, ShouldEqual, 42)

		So(isDigits("2026", 4), ShouldBeTrue)
		So(isDigits("202", 4), ShouldBeFalse)
		So(isDigits("20x6", 4), ShouldBeFalse)
	})
}

func Test_Routing_EdgeCases(t *testing.T) {
	Convey("With a router", t, func() {
		svc := covService()
		router, _ := covRouter(t, svc)

		Convey("robots.txt points at the sitemap", func() {
			w := covGet(router, "/florist-news/robots.txt")
			So(w.Code, ShouldEqual, http.StatusOK)
			So(w.Body.String(), ShouldContainSubstring, "Sitemap: http://example.com/florist-news/sitemap.xml")
		})

		Convey("a section parameter naming no section is a 404", func() {
			So(covGet(router, "/florist-news/news?section=nope").Code, ShouldEqual, http.StatusNotFound)
		})

		Convey("the plain news listing paginates and rejects pages past the end", func() {
			So(covGet(router, "/florist-news/news?page=2").Code, ShouldEqual, http.StatusOK)
			So(covGet(router, "/florist-news/news?page=999").Code, ShouldEqual, http.StatusNotFound)
		})

		Convey("malformed article URLs are 404s", func() {
			for _, path := range []string{
				"/florist-news/a/b/c",
				"/florist-news/article",
				"/florist-news/article?id=",
				"/florist-news/article?id=12x",
				"/florist-news/nope/2026/12/03/slug",
				"/florist-news/article/abc",
				"/florist-news/article/1234567890123",
				"/florist-news/world/xyz",
				"/florist-news/world/x/y/z",
			} {
				So(covGet(router, path).Code, ShouldEqual, http.StatusNotFound)
			}
		})

		Convey("static pages redirect to their canonical URL", func() {
			redirects := 0

			for i := 0; i < 80; i++ {
				slug := fmt.Sprintf("canon-%d", i)
				p := svc.Profile(slug)
				canonical := "/" + slug + p.PagePath("contact")

				alt := "/" + slug + "/contact"
				if p.URLs.Ext == "" {
					alt += ".html"
				}

				w := covGet(router, alt)
				So(w.Code, ShouldEqual, http.StatusMovedPermanently)
				So(w.Header().Get("Location"), ShouldEqual, canonical)

				redirects++
			}

			So(redirects, ShouldEqual, 80)
		})

		Convey("redirects keep the page parameter", func() {
			withAmp, withQuestion := 0, 0

			for i := 0; i < 400 && (withAmp == 0 || withQuestion == 0); i++ {
				slug := fmt.Sprintf("pagecanon-%d", i)
				p := svc.Profile(slug)
				cat := p.Categories[0]

				// Use a section parameter other than the site's own so the URL is never canonical.
				param := "section"
				if p.URLs.SectionQuery && p.URLs.SectionParam == param {
					param = "topic"
				}

				w := covGet(router, "/"+slug+"/news?"+param+"="+cat.Key+"&page=2")
				if w.Code != http.StatusMovedPermanently {
					continue
				}

				loc := w.Header().Get("Location")
				So(loc, ShouldEndWith, "page=2")

				if strings.HasSuffix(loc, "&page=2") {
					withAmp++
				} else {
					So(loc, ShouldEndWith, "?page=2")

					withQuestion++
				}
			}

			So(withAmp, ShouldBeGreaterThan, 0)
			So(withQuestion, ShouldBeGreaterThan, 0)
		})

		Convey("unknown assets, image kinds and extensions are 404s", func() {
			So(covGet(router, "/florist-news/_assets/nope.css").Code, ShouldEqual, http.StatusNotFound)
			So(covGet(router, "/florist-news/_img/other/a.png").Code, ShouldEqual, http.StatusNotFound)
			So(covGet(router, "/florist-news/_img/article/noext").Code, ShouldEqual, http.StatusNotFound)
			So(covGet(router, "/florist-news/_img/article/BAD_SEED.png").Code, ShouldEqual, http.StatusNotFound)
			So(covGet(router, "/florist-news/_img/article/a.gif").Code, ShouldEqual, http.StatusNotFound)
			So(covGet(router, "/florist-news/_img/article/a.jpeg").Code, ShouldEqual, http.StatusOK)
		})

		Convey("article images of sectioned sites use the article's category scene", func() {
			for i := 0; i < 40; i++ {
				slug := fmt.Sprintf("scene-%d", i)
				p := svc.Profile(slug)

				if p.Flat() {
					continue
				}

				items, _ := svc.Latest(p, "", 0, 1)
				So(items, ShouldNotBeEmpty)

				w := covGet(router, "/"+slug+"/_img/article/"+items[0].ID+".png")
				So(w.Code, ShouldEqual, http.StatusOK)

				break
			}
		})

		Convey("sitemaps of nested sites list their subsections", func() {
			found := false

			for i := 0; i < 120 && !found; i++ {
				slug := fmt.Sprintf("nest-%d", i)
				p := svc.Profile(slug)

				for parent, subs := range p.Subs {
					w := covGet(router, "/"+slug+"/sitemap.xml")
					So(w.Code, ShouldEqual, http.StatusOK)
					So(w.Body.String(), ShouldContainSubstring, p.SectionPath(subs[0].Path()))

					_ = parent
					found = true

					break
				}
			}

			So(found, ShouldBeTrue)
		})

		Convey("a page the service cannot produce is a 404", func() {
			router, _ := covRouter(t, pageOnlyMissing{svc})

			So(covGet(router, "/florist-news/contact").Code, ShouldEqual, http.StatusNotFound)
		})
	})
}

func Test_Logo(t *testing.T) {
	Convey("The favicon picks its typeface per site, deterministically", t, func() {
		router, _ := covRouter(t, covService())

		families := map[string]bool{}

		for i := 0; i < 200; i++ {
			slug := fmt.Sprintf("logo-%d", i)
			w := covGet(router, "/"+slug+"/_assets/logo.svg")

			So(w.Code, ShouldEqual, http.StatusOK)
			So(w.Header().Get("Content-Type"), ShouldEqual, "image/svg+xml")
			So(covGet(router, "/"+slug+"/_assets/logo.svg").Body.String(), ShouldEqual, w.Body.String())

			font := logoFontFor(slug)
			So(font, ShouldResemble, logoFontFor(slug))
			So(w.Body.String(), ShouldContainSubstring, html.EscapeString(font.Family)+`"`)
			So(w.Body.String(), ShouldContainSubstring, fmt.Sprintf(`font-weight="%d"`, font.Weight))

			families[font.Family] = true
		}

		So(len(logoFonts), ShouldBeGreaterThanOrEqualTo, 15)
		So(len(families), ShouldEqual, len(logoFonts))
	})

	Convey("Every font stack ends in a generic family", t, func() {
		for _, f := range logoFonts {
			generic := strings.HasSuffix(f.Family, "serif") || strings.HasSuffix(f.Family, "monospace")
			So(generic, ShouldBeTrue)
		}
	})
}
