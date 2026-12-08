package site_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"

	site_config "github.com/greencoda/sample-news-site-generator/internal/config/site"
	site_service "github.com/greencoda/sample-news-site-generator/internal/service/site"
)

var covNow = time.Date(2026, 12, 4, 23, 59, 0, 0, time.UTC)

func covService() site_service.IService {
	return site_service.NewServiceWithClock(testConfig, clockAt(covNow))
}

func Test_NewService(t *testing.T) {
	Convey("NewService builds a service on the real clock", t, func() {
		svc := site_service.NewService(site_service.ServiceParams{Config: testConfig})
		p := svc.Profile("florist-news")

		So(p.Name, ShouldEqual, "Florist News")
		So(svc.Today(p).Location(), ShouldEqual, p.Loc)
	})
}

func Test_Model(t *testing.T) {
	Convey("Category.Path is the key for top-level sections", t, func() {
		So(site_service.Category{Key: "world"}.Path(), ShouldEqual, "world")
		So(site_service.Category{Key: "europe", Parent: "world"}.Path(), ShouldEqual, "world/europe")
	})

	Convey("Writers falls back to the whole staff when nobody covers a section", t, func() {
		p := &site_service.Profile{Staff: []site_service.Person{{Name: "A", Beats: []string{"world"}}, {Name: "B", Beats: []string{"local"}}}}

		So(p.Writers("world"), ShouldResemble, p.Staff[:1])
		So(p.Writers("sports"), ShouldResemble, p.Staff)
	})

	Convey("Section lookups report misses", t, func() {
		p := &site_service.Profile{
			Categories: []site_service.Category{{Key: "world"}},
			Subs:       map[string][]site_service.Category{"world": {{Key: "europe", Parent: "world"}}},
		}

		_, ok := p.HasCategory("nope")
		So(ok, ShouldBeFalse)

		top, ok := p.HasSection("world")
		So(ok, ShouldBeTrue)
		So(top.Key, ShouldEqual, "world")

		got, ok := p.HasSection("world/europe")
		So(ok, ShouldBeTrue)
		So(got.Path(), ShouldEqual, "world/europe")

		_, ok = p.HasSection("world/asia")
		So(ok, ShouldBeFalse)

		_, ok = p.HasSection("other/europe")
		So(ok, ShouldBeFalse)

		_, ok = p.HasPage("nope")
		So(ok, ShouldBeFalse)
	})

	Convey("SectionLabel is just the category label without a subsection", t, func() {
		m := site_service.ArticleMeta{Category: site_service.Category{Key: "world", Label: "World"}}

		So(m.Section(), ShouldEqual, "world")
		So(m.SectionLabel(), ShouldEqual, "World")
	})
}

func Test_SanitizeName(t *testing.T) {
	Convey("SanitizeName cleans free text", t, func() {
		So(site_service.SanitizeName("  Hello, World!  "), ShouldEqual, "hello-world")
		So(site_service.SanitizeName("a___b"), ShouldEqual, "a_b")
		So(site_service.SanitizeName("--x--"), ShouldEqual, "x")
		So(site_service.SanitizeName("!!!"), ShouldEqual, "")
	})
}

func Test_URLHelpers(t *testing.T) {
	Convey("DecodeArticleID rejects ids that cannot be produced", t, func() {
		p := &site_service.Profile{IDOffset: 1000}

		_, _, ok := p.DecodeArticleID(1050)
		So(ok, ShouldBeFalse)

		_, _, ok = p.DecodeArticleID(1200) // number 0
		So(ok, ShouldBeFalse)

		date, n, ok := p.DecodeArticleID(1000 + 20000*100 + 7)
		So(ok, ShouldBeTrue)
		So(n, ShouldEqual, 7)
		So(date, ShouldEqual, time.Unix(20000*86400, 0).UTC().Format("2006-01-02"))
	})

	Convey("SectionPath follows the site's scheme", t, func() {
		query := &site_service.Profile{URLs: site_service.URLScheme{SectionQuery: true, SectionParam: "cat"}}
		prefixed := &site_service.Profile{URLs: site_service.URLScheme{SectionPrefix: "topics", Ext: ".html"}}
		bare := &site_service.Profile{}

		So(query.SectionPath("world/europe"), ShouldEqual, "/news?cat=world/europe")
		So(prefixed.SectionPath("world"), ShouldEqual, "/topics/world.html")
		So(bare.SectionPath("world"), ShouldEqual, "/world")
	})

	Convey("PagePath appends the extension", t, func() {
		p := &site_service.Profile{URLs: site_service.URLScheme{Ext: ".htm"}}

		So(p.PagePath("about"), ShouldEqual, "/about.htm")
	})

	Convey("ArticlePath covers every URL scheme", t, func() {
		m := site_service.ArticleMeta{
			ID:        "2026-12-03-2",
			Date:      time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC),
			Number:    2,
			Category:  site_service.Category{Key: "world"},
			TitleSlug: "slug",
		}
		p := &site_service.Profile{IDOffset: 100}
		id := p.ArticleNumericID(m)

		cases := map[string]string{
			site_service.ArticleCatDatePath: "/world/2026/12/03/slug.html",
			site_service.ArticleDatePath:    "/2026/12/03/slug.html",
			site_service.ArticleID:          fmt.Sprintf("/story/%d.html", id),
			site_service.ArticleCatIDSlug:   fmt.Sprintf("/world/%d-slug.html", id),
			site_service.ArticleCatID:       fmt.Sprintf("/world/%d.html", id),
			site_service.ArticleQuery:       fmt.Sprintf("/view?pid=%d", id),
			site_service.ArticleCatDateSlug: "/world/2026-12-03-2-slug.html",
			"unknown":                       "/world/2026-12-03-2-slug.html",
		}

		for kind, want := range cases {
			p.URLs = site_service.URLScheme{Article: kind, ArticlePrefix: "story", Endpoint: "view", IDParam: "pid", Ext: ".html"}

			So(p.ArticlePath(m), ShouldEqual, want)
		}
	})

	Convey("TrimExt strips only .html and .htm", t, func() {
		So(site_service.TrimExt("a.html"), ShouldEqual, "a")
		So(site_service.TrimExt("a.htm"), ShouldEqual, "a")
		So(site_service.TrimExt("a.php"), ShouldEqual, "a.php")
		So(site_service.TrimExt("a"), ShouldEqual, "a")
	})
}

func Test_Article_Misses(t *testing.T) {
	Convey("Article lookups that cannot resolve return false", t, func() {
		svc := covService()
		p := svc.Profile("florist-news")

		items, _ := svc.Latest(p, "", 0, 1)
		So(items, ShouldNotBeEmpty)

		date := items[0].Date.Format("2006-01-02")

		_, ok := svc.Article(p, "not-a-date", 1)
		So(ok, ShouldBeFalse)

		_, ok = svc.Article(p, date, 0)
		So(ok, ShouldBeFalse)

		_, ok = svc.Article(p, date, 99)
		So(ok, ShouldBeFalse)

		Convey("including ones published later than the clock", func() {
			early := site_service.NewServiceWithClock(testConfig, clockAt(items[0].Published.Add(-time.Minute)))

			_, ok := early.Article(early.Profile("florist-news"), date, items[0].Number)
			So(ok, ShouldBeFalse)
		})

		Convey("ArticleByID rejects ids that do not decode", func() {
			_, ok := svc.ArticleByID(p, 1)
			So(ok, ShouldBeFalse)
		})

		Convey("ArticleBySlug rejects bad dates and unknown slugs", func() {
			_, ok := svc.ArticleBySlug(p, "garbage", "x")
			So(ok, ShouldBeFalse)

			_, ok = svc.ArticleBySlug(p, date, "no-such-headline")
			So(ok, ShouldBeFalse)
		})
	})
}

func Test_ArticleCategory(t *testing.T) {
	Convey("ArticleCategory resolves ids and rejects malformed ones", t, func() {
		svc := covService()
		p := svc.Profile("florist-news")

		items, _ := svc.Latest(p, "", 0, 5)
		So(items, ShouldNotBeEmpty)

		for _, m := range items {
			cat, ok := svc.ArticleCategory(p, m.ID)
			So(ok, ShouldBeTrue)
			So(cat.Key, ShouldEqual, m.Category.Key)
		}

		day := items[0].Date.Format("2006-01-02")

		for _, bad := range []string{
			"",
			"2026-12-0",
			"2026-12-03x1",
			"2026-12-03-",
			"2026-12-03-x",
			"2026-12-03-0",
			"9999-12-03-1",
			"2000-01-01-1",
			"20xx-12-03-1",
			day + "-99",
		} {
			_, ok := svc.ArticleCategory(p, bad)
			So(ok, ShouldBeFalse)
		}
	})
}

func Test_Related(t *testing.T) {
	Convey("Related prefers the same section and fills up from the whole site", t, func() {
		svc := covService()

		for i := 0; i < 20; i++ {
			p := svc.Profile(fmt.Sprintf("related-%d", i))

			items, _ := svc.Latest(p, "", 0, 1)
			if len(items) == 0 {
				continue
			}

			art, ok := svc.Article(p, items[0].Date.Format("2006-01-02"), items[0].Number)
			So(ok, ShouldBeTrue)

			for _, limit := range []int{1, 3, 40} {
				rel := svc.Related(p, art, limit)
				So(len(rel), ShouldBeLessThanOrEqualTo, limit)

				seen := map[string]bool{}

				for _, m := range rel {
					So(m.ID, ShouldNotEqual, art.ID)
					So(seen[m.ID], ShouldBeFalse)

					seen[m.ID] = true
				}
			}
		}
	})
}

func Test_Pages_AllKinds(t *testing.T) {
	Convey("Every page a site can have generates content", t, func() {
		svc := covService()
		slugs := map[string]bool{}

		for i := 0; i < 150; i++ {
			p := svc.Profile(fmt.Sprintf("pages-%d", i))

			for _, pg := range p.Pages {
				slugs[pg.Slug] = true

				c, ok := svc.Page(p, pg.Slug)
				So(ok, ShouldBeTrue)
				So(c.Paragraphs, ShouldNotBeEmpty)

				switch pg.Slug {
				case "team":
					So(c.Staff, ShouldNotBeEmpty)
				case "gallery":
					So(c.Gallery, ShouldHaveLength, 12)
				case "contact":
					So(c.Contact, ShouldNotBeNil)
				}
			}

			_, ok := svc.Page(p, "no-such-page")
			So(ok, ShouldBeFalse)
		}

		for _, want := range []string{"about", "our-story", "team", "gallery", "contact", "advertise", "careers", "privacy"} {
			So(slugs, ShouldContainKey, want)
		}
	})
}

func Test_FrequencyOption(t *testing.T) {
	Convey("The freq option round-trips through the slug", t, func() {
		for _, f := range site_service.Frequencies {
			o := site_service.Options{Frequency: f}
			slug, err := o.Slug("news-site")
			So(err, ShouldBeNil)
			So(slug, ShouldStartWith, "news-site__")
			So(slug, ShouldHaveLength, len("news-site__")+site_service.CodeLen)

			got, base := site_service.ParseSlug(slug)
			So(got, ShouldResemble, o)
			So(base, ShouldEqual, "news-site")
		}

		o, base := site_service.ParseSlug("a__freq-hourly")
		So(o.IsZero(), ShouldBeTrue)
		So(base, ShouldEqual, "a__freq-hourly")

		_, err := site_service.Options{Frequency: "hourly"}.Slug("a")
		So(err, ShouldNotBeNil)
	})

	Convey("Sites without the option are unchanged", t, func() {
		p := covService().Profile("florist-news")

		So(p.Frequency, ShouldBeEmpty)
		So(p.PublishDay, ShouldEqual, 0)
	})
}

func Test_FrequencyBehaviour(t *testing.T) {
	// A long window makes weekly and monthly sites produce enough articles to count.
	cfg := *testConfig
	cfg.HistoryMonths = 6
	svc := site_service.NewServiceWithClock(&cfg, clockAt(covNow))

	articles := func(freq string) (*site_service.Profile, []site_service.ArticleMeta) {
		slug, err := site_service.Options{Frequency: freq}.Slug("freq-site")
		So(err, ShouldBeNil)

		p := svc.Profile(slug)
		So(p.Frequency, ShouldEqual, freq)

		return p, svc.All(p)
	}

	perDay := func(items []site_service.ArticleMeta) map[string]int {
		out := map[string]int{}
		for _, m := range items {
			out[m.Date.Format("2006-01-02")]++
		}

		return out
	}

	Convey("multi publishes up to the configured maximum, on weekends too", t, func() {
		p, items := articles(site_service.FrequencyMulti)
		So(p.MaxPerDay, ShouldEqual, cfg.MaxArticlesPerDay)
		So(p.WeekdaysOnly, ShouldBeFalse)

		most, weekend := 0, false

		for _, m := range items {
			if m.Date.Weekday() == time.Saturday || m.Date.Weekday() == time.Sunday {
				weekend = true
			}
		}

		for _, n := range perDay(items) {
			most = max(most, n)
		}

		So(weekend, ShouldBeTrue)
		So(most, ShouldBeGreaterThan, 3)
		So(most, ShouldBeLessThanOrEqualTo, cfg.MaxArticlesPerDay)
	})

	Convey("daily publishes exactly one article every day", t, func() {
		_, items := articles(site_service.FrequencyDaily)
		days := perDay(items)

		So(len(days), ShouldBeGreaterThan, 150)

		for _, n := range days {
			So(n, ShouldEqual, 1)
		}
	})

	Convey("weekdays publishes one to three articles Monday to Friday only", t, func() {
		p, items := articles(site_service.FrequencyWeekdays)
		So(p.MaxPerDay, ShouldEqual, 3)

		for _, m := range items {
			So(m.Date.Weekday(), ShouldNotEqual, time.Saturday)
			So(m.Date.Weekday(), ShouldNotEqual, time.Sunday)
		}

		for _, n := range perDay(items) {
			So(n, ShouldBeBetweenOrEqual, 1, 3)
		}
	})

	Convey("weekly publishes one article, always on the same weekday", t, func() {
		p, items := articles(site_service.FrequencyWeekly)
		So(items, ShouldNotBeEmpty)
		So(len(items), ShouldBeBetween, 20, 30)

		for _, m := range items {
			So(int(m.Date.Weekday()), ShouldEqual, p.PublishDay)
		}

		for _, n := range perDay(items) {
			So(n, ShouldEqual, 1)
		}
	})

	Convey("monthly publishes one article on the same day of every month", t, func() {
		p, items := articles(site_service.FrequencyMonthly)
		So(p.PublishDay, ShouldBeBetweenOrEqual, 1, 28)
		So(len(items), ShouldBeBetweenOrEqual, 5, 7)

		for _, m := range items {
			So(m.Date.Day(), ShouldEqual, p.PublishDay)
		}
	})

	Convey("a pinned frequency never exceeds a smaller configured maximum", t, func() {
		small := site_service.NewServiceWithClock(&site_config.Config{HistoryMonths: 2, MaxArticlesPerDay: 2}, clockAt(covNow))

		for _, f := range []string{site_service.FrequencyMulti, site_service.FrequencyWeekdays} {
			slug, _ := site_service.Options{Frequency: f}.Slug("small-site")
			p := small.Profile(slug)

			So(p.MaxPerDay, ShouldEqual, 2)

			for _, n := range perDay(small.All(p)) {
				So(n, ShouldBeLessThanOrEqualTo, 2)
			}
		}
	})
}

func Test_CompactCode(t *testing.T) {
	space := site_service.Space()

	Convey("The space lists every selectable value in a stable order", t, func() {
		So(space.Country, ShouldContain, "de")
		So(space.Country[0], ShouldEqual, "us")
		So(space.Lang, ShouldResemble, site_service.Languages)
		So(space.Date[0], ShouldEqual, "dmy")
		So(space.Structure, ShouldResemble, site_service.Structures)
		So(space.Frequency, ShouldResemble, site_service.Frequencies)
	})

	Convey("Every single option round-trips as a fixed-width alphanumeric code", t, func() {
		check := func(o site_service.Options) {
			code, ok := o.EncodeCode()
			So(ok, ShouldBeTrue)
			So(code, ShouldHaveLength, site_service.CodeLen)
			So(strings.Trim(code, "0123456789abcdefghijklmnopqrstuvwxyz"), ShouldBeEmpty)

			got, ok := site_service.DecodeCode(code)
			So(ok, ShouldBeTrue)
			So(got, ShouldResemble, o)
		}

		for _, v := range space.Country {
			check(site_service.Options{Country: v})
		}

		for _, v := range space.Lang {
			check(site_service.Options{Lang: v})
		}

		for _, v := range space.Date {
			check(site_service.Options{Date: v})
		}

		for _, v := range space.Structure {
			check(site_service.Options{Structure: v})
		}

		for _, v := range space.Frequency {
			check(site_service.Options{Frequency: v})
		}

		check(site_service.Options{JS: true})

		last := func(l []string) string { return l[len(l)-1] }

		check(site_service.Options{
			Country: last(space.Country), Lang: last(space.Lang), Date: last(space.Date),
			Structure: last(space.Structure), Frequency: last(space.Frequency), JS: true,
		})
	})

	Convey("Every list fits in its slots, so appending values never changes existing codes", t, func() {
		So(len(space.Country), ShouldBeLessThan, space.Cap.Country)
		So(len(space.Lang), ShouldBeLessThan, space.Cap.Lang)
		So(len(space.Date), ShouldBeLessThan, space.Cap.Date)
		So(len(space.Structure), ShouldBeLessThan, space.Cap.Structure)
		So(len(space.Frequency), ShouldBeLessThan, space.Cap.Frequency)
	})

	Convey("Codes of existing option sets are pinned", t, func() {
		for want, o := range map[string]site_service.Options{
			"00000w": {JS: true},
			"000074": {Frequency: "weekly"},
			"00lrsx": {Country: "us"},
			"01akc4": {Country: "de", Lang: "de", Date: "ymd", Structure: "nested", JS: true},
		} {
			code, ok := o.EncodeCode()
			So(ok, ShouldBeTrue)
			So(code, ShouldEqual, want)
		}
	})

	Convey("Distinct option sets get distinct codes", t, func() {
		seen := map[string]bool{}

		for _, cc := range append([]string{""}, space.Country...) {
			for _, l := range append([]string{""}, space.Lang...) {
				for _, f := range append([]string{""}, space.Frequency...) {
					o := site_service.Options{Country: cc, Lang: l, Frequency: f}
					code, ok := o.EncodeCode()
					So(ok, ShouldBeTrue)

					if o.IsZero() {
						So(code, ShouldBeEmpty)

						continue
					}

					So(seen[code], ShouldBeFalse)

					seen[code] = true
				}
			}
		}
	})

	Convey("Values outside the lists cannot be coded", t, func() {
		for _, o := range []site_service.Options{
			{Country: "zz"}, {Lang: "xx"}, {Date: "nope"}, {Structure: "bogus"}, {Frequency: "hourly"},
		} {
			_, ok := o.EncodeCode()
			So(ok, ShouldBeFalse)
		}
	})

	Convey("Codes that are malformed, empty, uppercase or out of range are rejected", t, func() {
		for _, bad := range []string{
			"", "abcde", "abcdefg", "000000", "ABCDEF", "-00001", "ab-cde", "zzzzzz",
			"000001", // wrong check value
		} {
			_, ok := site_service.DecodeCode(bad)
			So(ok, ShouldBeFalse)
		}

		// A correct check value around a slot beyond the end of a list.
		_, ok := site_service.DecodeCode(forgeCode(len(space.Frequency)+2, 0))
		So(ok, ShouldBeFalse)

		// A correct check value around digits beyond the last option.
		_, ok = site_service.DecodeCode(forgeCode(1<<22, 0))
		So(ok, ShouldBeFalse)
	})

	Convey("Slugs carry the compact code, and unrelated suffixes stay plain names", t, func() {
		slug, err := site_service.Options{Country: "de", JS: true}.Slug("My Paper")
		So(err, ShouldBeNil)

		o, name := site_service.ParseSlug(slug)
		So(o, ShouldResemble, site_service.Options{Country: "de", JS: true})
		So(name, ShouldEqual, "my-paper")

		for _, plain := range []string{"my__paper", "my__world", "a__00000", "__abcde"} {
			o, name := site_service.ParseSlug(plain)
			So(o.IsZero(), ShouldBeTrue)
			So(name, ShouldEqual, plain)
		}

		slug, err = site_service.Options{}.Slug("plain")
		So(err, ShouldBeNil)
		So(slug, ShouldEqual, "plain")
	})
}

// forgeCode builds a code with a valid check value around n (shifted left by one).
func forgeCode(n, js int) string {
	n = n*2 + js
	code := strconv.FormatInt(int64(n*31+n%31), 36)

	return strings.Repeat("0", site_service.CodeLen-len(code)) + code
}

func Test_ScriptNames(t *testing.T) {
	Convey("Sites in a language with its own script show their name in it", t, func() {
		svc := covService()

		profile := func(cc, lang string) *site_service.Profile {
			slug, err := site_service.Options{Country: cc, Lang: lang}.Slug("florist-news")
			So(err, ShouldBeNil)

			return svc.Profile(slug)
		}

		ja := profile("jp", "ja")
		So(ja.Country.Code, ShouldEqual, "JP")
		So(ja.Lang.Code, ShouldEqual, "ja")
		So(ja.Name, ShouldEqual, "フロリスト・ネウス")
		So(ja.Topic, ShouldEqual, "フロリスト")
		So(ja.HTMLLang, ShouldEqual, "ja")
		So(ja.Loc.String(), ShouldEqual, "Asia/Tokyo")

		So(profile("ru", "ru").Name, ShouldEqual, "Флорист Неус")
		So(profile("ru", "ru").Country.Code, ShouldEqual, "RU")
		So(profile("kr", "ko").Name, ShouldEqual, "프로리스트 네우스")
		So(profile("kr", "ko").Loc.String(), ShouldEqual, "Asia/Seoul")
		So(profile("in", "hi").Name, ShouldEqual, "फ्लोरिस्ट नेउस")
		So(profile("cn", "zh").Name, ShouldEqual, "夫洛里斯特·内乌斯")

		Convey("while Latin-script languages keep the English name", func() {
			So(profile("de", "de").Name, ShouldEqual, "Florist News")
			So(profile("jp", "en").Name, ShouldEqual, "Florist News")
			So(profile("jp", "en").Lang.Code, ShouldEqual, "en")
		})

		Convey("and a Japanese site publishes Japanese articles", func() {
			items, _ := svc.Latest(ja, "", 0, 3)
			So(items, ShouldNotBeEmpty)

			art, ok := svc.Article(ja, items[0].Date.Format("2006-01-02"), items[0].Number)
			So(ok, ShouldBeTrue)
			So(art.Paragraphs[0], ShouldContainSubstring, "。")
		})
	})
}
