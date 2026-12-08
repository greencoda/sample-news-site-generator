package site_test

import (
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	. "github.com/smartystreets/goconvey/convey"

	app_config "github.com/greencoda/sample-news-site-generator/internal/config/app"
	site_config "github.com/greencoda/sample-news-site-generator/internal/config/site"
	site_controller "github.com/greencoda/sample-news-site-generator/internal/controller/site"
	site_service "github.com/greencoda/sample-news-site-generator/internal/service/site"
)

func newRouter(t *testing.T) (*gin.Engine, site_service.IService) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	cfg := &site_config.Config{HistoryMonths: 4, MaxArticlesPerDay: 10, ArticlesPerPage: 12, FeedSize: 30}
	now := time.Date(2026, 12, 4, 23, 30, 0, 0, time.UTC)
	svc := site_service.NewServiceWithClock(cfg, func() time.Time { return now })

	ctrl, err := site_controller.NewController(site_controller.ControllerParams{Service: svc, Config: cfg, App: &app_config.Config{ImageID: "test-image"}})
	if err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.RedirectTrailingSlash = false
	router.GET("/", ctrl.Index)
	router.GET("/_new", ctrl.Generate)
	router.GET("/:site", ctrl.Handler)
	router.GET("/:site/*path", ctrl.Handler)

	return router, svc
}

func get(router *gin.Engine, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

	return w
}

func Test_Site(t *testing.T) {
	Convey("With the site controller", t, func() {
		router, svc := newRouter(t)

		Convey("the landing page is a configurator", func() {
			w := get(router, "/")
			So(w.Code, ShouldEqual, http.StatusOK)
			So(w.Body.String(), ShouldContainSubstring, `name="structure"`)
			So(w.Body.String(), ShouldContainSubstring, `<option value="de">Germany</option>`)
			So(w.Body.String(), ShouldContainSubstring, `<option value="ymd">`)
			So(w.Body.String(), ShouldContainSubstring, `Version: <code>test-image</code>`)
		})

		Convey("/_new redirects to the configured site", func() {
			w := get(router, "/_new?name=My+Paper&country=DE&lang=de&date=ymd&structure=nested")
			So(w.Code, ShouldEqual, http.StatusFound)
			So(w.Header().Get("Location"), ShouldEqual, "/my-paper__01akb8")

			long, _ := site_service.ParseSlug("my-paper__cc-de_lang-de_date-ymd_sec-nested")
			compact, _ := site_service.ParseSlug("my-paper__01akb8")
			So(compact, ShouldResemble, long)

			So(get(router, "/_new").Code, ShouldEqual, http.StatusBadRequest)
			So(get(router, "/_new?name=x&country=zz").Code, ShouldEqual, http.StatusBadRequest)
			So(get(router, "/_new?name=x&date=nope").Code, ShouldEqual, http.StatusBadRequest)

			w = get(router, "/_new?name=plain")
			So(w.Header().Get("Location"), ShouldEqual, "/plain")
		})

		Convey("a configured site serves its pages and links stay inside it", func() {
			slug := "my-paper__cc-de_lang-de_date-ymd_sec-nested"
			home := get(router, "/"+slug)
			So(home.Code, ShouldEqual, http.StatusOK)
			So(home.Body.String(), ShouldContainSubstring, `lang="de"`)
			So(home.Body.String(), ShouldContainSubstring, "My Paper")
			So(home.Body.String(), ShouldContainSubstring, "/"+slug+"/")

			contact := get(router, "/"+slug+svc.Profile(slug).PagePath("contact"))
			So(contact.Code, ShouldEqual, http.StatusOK)
			So(contact.Body.String(), ShouldContainSubstring, "Deutschland")
		})

		Convey("a JavaScript-only site serves an empty shell until its content is requested", func() {
			slug := "spa-paper__js-on"
			shell := get(router, "/"+slug)
			So(shell.Code, ShouldEqual, http.StatusOK)
			So(shell.Header().Get("Vary"), ShouldEqual, "X-Render")
			So(shell.Body.String(), ShouldContainSubstring, "<noscript>")
			So(shell.Body.String(), ShouldNotContainSubstring, "<article")
			So(shell.Body.String(), ShouldNotContainSubstring, "<a href")

			req := httptest.NewRequest(http.MethodGet, "/"+slug, nil)
			req.Header.Set("X-Render", "content")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			So(w.Code, ShouldEqual, http.StatusOK)
			So(w.Body.String(), ShouldContainSubstring, "Spa Paper")
			So(w.Body.String(), ShouldContainSubstring, "<a href")

			// errors keep their status, assets and feeds stay plain
			So(get(router, "/"+slug+"/nope").Code, ShouldEqual, http.StatusNotFound)
			So(get(router, "/"+slug+"/feed.xml").Body.String(), ShouldContainSubstring, "<rss")
			So(get(router, "/"+slug+"/_assets/style.css").Code, ShouldEqual, http.StatusOK)

			// without the option the site is plain HTML
			plain := get(router, "/spa-paper")
			So(plain.Body.String(), ShouldContainSubstring, "<a href")
			So(plain.Header().Get("Vary"), ShouldEqual, "")
		})

		Convey("the landing page offers every publishing frequency", func() {
			body := get(router, "/").Body.String()

			So(body, ShouldContainSubstring, `name="freq"`)

			for _, f := range site_service.Frequencies {
				So(body, ShouldContainSubstring, `<option value="`+f+`">`)
			}
		})

		Convey("/_new accepts a publishing frequency", func() {
			w := get(router, "/_new?name=x&freq=Weekly")
			So(w.Code, ShouldEqual, http.StatusFound)
			So(w.Header().Get("Location"), ShouldEqual, "/x__000074")

			So(get(router, "/_new?name=x&freq=hourly").Code, ShouldEqual, http.StatusBadRequest)
		})

		Convey("a site with a pinned frequency serves its articles", func() {
			So(get(router, "/daily-paper__freq-daily").Code, ShouldEqual, http.StatusOK)
			So(get(router, "/daily-paper__freq-daily/feed.xml").Body.String(), ShouldContainSubstring, "<item>")
		})

		Convey("/_new accepts the JavaScript flag", func() {
			w := get(router, "/_new?name=x&js=true")
			So(w.Header().Get("Location"), ShouldEqual, "/x__00000w")
			So(get(router, "/_new?name=x&js=false").Header().Get("Location"), ShouldEqual, "/x")
		})

		Convey("the first path segment selects a deterministic site", func() {
			a, b := get(router, "/florist-news"), get(router, "/florist-news/")
			So(a.Code, ShouldEqual, http.StatusOK)
			So(a.Body.String(), ShouldEqual, b.Body.String())
			So(a.Body.String(), ShouldContainSubstring, "Florist News")
			So(a.Body.String(), ShouldNotEqual, get(router, "/harbor-times").Body.String())
			So(get(router, "/FLORIST-NEWS").Body.String(), ShouldEqual, a.Body.String())
		})

		Convey("every site has a contact page with a location", func() {
			w := get(router, "/florist-news/contact")
			So(w.Code, ShouldEqual, http.StatusOK)
			So(w.Body.String(), ShouldContainSubstring, `class="adr"`)
			So(w.Body.String(), ShouldContainSubstring, "PostalAddress")
		})

		Convey("articles and sections are reachable through each site's own URL scheme", func() {
			articleLink := regexp.MustCompile(`<h2><a href="([^"]+)"`)
			kinds := map[string]bool{}

			for i := 0; i < 80; i++ {
				slug := fmt.Sprintf("urls-%d", i)
				home := get(router, "/"+slug).Body.String()

				link := articleLink.FindStringSubmatch(home)
				So(link, ShouldNotBeNil)

				href := html.UnescapeString(link[1])
				w := get(router, href)
				So(href, ShouldStartWith, "/"+slug+"/")
				So(w.Code, ShouldEqual, http.StatusOK)
				So(w.Body.String(), ShouldContainSubstring, "NewsArticle")
				So(get(router, href).Body.String(), ShouldEqual, w.Body.String())

				kinds[svc.Profile(slug).URLs.Article] = true

				// Every section link in the nav works and lists articles.
				nav := regexp.MustCompile(`<nav class="nav"[^>]*>(.*?)</nav>`).FindStringSubmatch(strings.ReplaceAll(home, "\n", " "))
				So(nav, ShouldNotBeNil)

				for _, m := range regexp.MustCompile(`href="([^"]+)"`).FindAllStringSubmatch(nav[1], -1)[1:] {
					So(get(router, html.UnescapeString(m[1])).Code, ShouldEqual, http.StatusOK)
				}
			}

			So(len(kinds), ShouldEqual, 7)
		})

		Convey("nested sections have pages, breadcrumbs and nested article URLs", func() {
			checked := 0

			for i := 0; i < 120 && checked < 25; i++ {
				slug := fmt.Sprintf("nest-%d", i)
				p := svc.Profile(slug)

				for parent, subs := range p.Subs {
					sub := subs[0]

					// the sub-section page, its parent, and the dropdown on the home page
					w := get(router, "/"+slug+p.SectionPath(sub.Path()))
					So(w.Code, ShouldEqual, http.StatusOK)
					So(w.Body.String(), ShouldContainSubstring, `class="crumbs"`)
					So(w.Body.String(), ShouldContainSubstring, `class="subnav"`)
					So(get(router, "/"+slug+p.SectionPath(parent)).Code, ShouldEqual, http.StatusOK)
					So(get(router, "/"+slug).Body.String(), ShouldContainSubstring, `class="drop"`)

					items, _ := svc.Latest(p, sub.Path(), 0, 1)
					if len(items) == 0 {
						continue
					}

					// the article lives under /<section>/<sub>/... (or an id/query form), with breadcrumbs
					articlePath := "/" + slug + p.ArticlePath(items[0])
					a := get(router, articlePath)
					So(a.Code, ShouldEqual, http.StatusOK)
					So(a.Body.String(), ShouldContainSubstring, `class="crumbs"`)
					So(a.Body.String(), ShouldContainSubstring, sub.Label)

					// the flat parent-only legacy form redirects to the canonical nested URL
					legacy := "/" + slug + "/" + parent + "/" + items[0].ID + "-" + items[0].TitleSlug
					lw := get(router, legacy)
					if lw.Code == http.StatusMovedPermanently {
						So(lw.Header().Get("Location"), ShouldEqual, articlePath)
					} else {
						So(legacy, ShouldEqual, articlePath)
					}

					// an unknown sub-section is a 404
					So(get(router, "/"+slug+p.SectionPath(parent+"/nope")).Code, ShouldEqual, http.StatusNotFound)

					checked++

					break
				}
			}

			So(checked, ShouldBeGreaterThanOrEqualTo, 10)
		})

		Convey("URLs of another scheme are redirected to the site's canonical URL", func() {
			p := svc.Profile("florist-news")
			items, _ := svc.Latest(p, "", 0, 1)
			m := items[0]
			canonical := "/florist-news" + p.ArticlePath(m)
			id := strconv.Itoa(p.ArticleNumericID(m))

			for _, legacy := range []string{
				"/florist-news/" + m.Category.Key + "/" + m.ID + "-" + m.TitleSlug,
				"/florist-news/" + m.Category.Key + "/" + id,
				"/florist-news/" + m.Category.Key + "/" + id + "-" + m.TitleSlug + ".html",
				"/florist-news/article/" + id,
				"/florist-news/article.php?id=" + id,
				"/florist-news/" + m.Date.Format("2006/01/02") + "/" + m.TitleSlug,
			} {
				w := get(router, legacy)
				if w.Code == http.StatusMovedPermanently {
					So(w.Header().Get("Location"), ShouldEqual, canonical)
				} else {
					So(legacy, ShouldEqual, canonical)
				}
			}

			So(get(router, canonical).Code, ShouldEqual, http.StatusOK)
			So(get(router, "/florist-news/"+m.Category.Key+"/"+id+"-wrong-slug").Code, ShouldEqual, http.StatusMovedPermanently)
		})

		Convey("images, feeds and styles are served", func() {
			for path, ct := range map[string]string{
				"/florist-news/_img/article/2026-12-01-1.svg": "image/svg+xml",
				"/florist-news/_img/article/2026-12-01-1.png": "image/png",
				"/florist-news/_img/article/2026-12-01-1.jpg": "image/jpeg",
				"/florist-news/_img/avatar/staff-1.png":       "image/png",
				"/florist-news/_img/gallery/gallery-3.jpg":    "image/jpeg",
				"/florist-news/_assets/style.css":             "text/css; charset=utf-8",
				"/florist-news/_assets/logo.svg":              "image/svg+xml",
				"/florist-news/feed.xml":                      "application/rss+xml; charset=utf-8",
				"/florist-news/sitemap.xml":                   "application/xml; charset=utf-8",
			} {
				w := get(router, path)
				So(w.Code, ShouldEqual, http.StatusOK)
				So(w.Header().Get("Content-Type"), ShouldEqual, ct)
			}

			So(get(router, "/florist-news/_img/article/a.svg").Body.String(), ShouldEqual, get(router, "/florist-news/_img/article/a.svg").Body.String())
			So(get(router, "/florist-news/_img/article/a.svg").Body.String(), ShouldNotEqual, get(router, "/florist-news/_img/article/b.svg").Body.String())
		})

		Convey("unknown things are 404", func() {
			So(get(router, "/florist-news/nope").Code, ShouldEqual, http.StatusNotFound)
			So(get(router, "/bad.slug").Code, ShouldEqual, http.StatusNotFound)
			So(get(router, "/florist-news/world/2026-12-05-1-x").Code, ShouldEqual, http.StatusNotFound)
			So(get(router, "/florist-news/article/1").Code, ShouldEqual, http.StatusNotFound)
			So(get(router, "/florist-news/article?id=999").Code, ShouldEqual, http.StatusNotFound)
		})
	})
}

func Test_Languages_And_Japan(t *testing.T) {
	Convey("The language selector names each language in its own words and in English", t, func() {
		router, svc := newRouter(t)
		body := get(router, "/").Body.String()

		So(body, ShouldContainSubstring, `<option value="en">English</option>`)
		So(body, ShouldContainSubstring, `<option value="de">Deutsch (German)</option>`)
		So(body, ShouldContainSubstring, `<option value="zh">中文 (Chinese)</option>`)
		So(body, ShouldContainSubstring, `<option value="hi">हिन्दी (Hindi)</option>`)
		So(body, ShouldContainSubstring, `<option value="ja">日本語 (Japanese)</option>`)
		So(body, ShouldContainSubstring, `<option value="ru">Русский (Russian)</option>`)
		So(body, ShouldContainSubstring, `<option value="ko">한국어 (Korean)</option>`)
		So(body, ShouldContainSubstring, `<option value="jp">Japan</option>`)
		So(body, ShouldContainSubstring, `<option value="ru">Russia</option>`)
		So(body, ShouldContainSubstring, `<option value="kr">South Korea</option>`)

		Convey("and a Japanese site is served with a katakana name and favicon", func() {
			w := get(router, "/_new?name=Florist+News&country=jp&lang=ja")
			So(w.Code, ShouldEqual, http.StatusFound)

			slug := strings.TrimPrefix(w.Header().Get("Location"), "/")
			home := get(router, "/"+slug)

			So(home.Code, ShouldEqual, http.StatusOK)
			So(home.Body.String(), ShouldContainSubstring, `lang="ja"`)
			So(home.Body.String(), ShouldContainSubstring, "フロリスト・ネウス")
			So(svc.Profile(slug).Name, ShouldEqual, "フロリスト・ネウス")

			logo := get(router, "/"+slug+"/_assets/logo.svg").Body.String()
			So(logo, ShouldContainSubstring, ">フ</text>")
			So(logo, ShouldContainSubstring, "Hiragino")
		})

		Convey("and Russian and Korean sites show their names in their own script", func() {
			ru := strings.TrimPrefix(get(router, "/_new?name=Florist+News&country=ru&lang=ru").Header().Get("Location"), "/")
			So(get(router, "/"+ru).Body.String(), ShouldContainSubstring, "Флорист Неус")
			So(get(router, "/"+ru+"/_assets/logo.svg").Body.String(), ShouldContainSubstring, ">Ф</text>")

			ko := strings.TrimPrefix(get(router, "/_new?name=Florist+News&country=kr&lang=ko").Header().Get("Location"), "/")
			So(get(router, "/"+ko).Body.String(), ShouldContainSubstring, "프로리스트 네우스")

			logo := get(router, "/"+ko+"/_assets/logo.svg").Body.String()
			So(logo, ShouldContainSubstring, ">프</text>")
			So(logo, ShouldContainSubstring, "Malgun Gothic")
			So(svc.Profile(ko).Lang.Code, ShouldEqual, "ko")
		})
	})
}
