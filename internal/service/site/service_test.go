package site_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"

	site_config "github.com/greencoda/sample-news-site-generator/internal/config/site"
	"github.com/greencoda/sample-news-site-generator/internal/service/geo"
	site_service "github.com/greencoda/sample-news-site-generator/internal/service/site"
)

var testConfig = &site_config.Config{HistoryMonths: 4, MaxArticlesPerDay: 10, ArticlesPerPage: 12, FeedSize: 30}

func clockAt(t time.Time) func() time.Time { return func() time.Time { return t } }

func Test_ProfileDistribution(t *testing.T) {
	Convey("Across many sites", t, func() {
		svc := site_service.NewServiceWithClock(testConfig, time.Now)

		const total = 20000

		groups := map[geo.Group]int{}
		english, nativeCapable, nativeLang := 0, 0, 0

		for i := 0; i < total; i++ {
			p := svc.Profile(fmt.Sprintf("site-%d", i))
			groups[p.Country.Group]++

			if p.Country.Lang != "en" {
				nativeCapable++

				if p.Lang.Code == p.Country.Lang {
					nativeLang++
				}
			} else {
				So(p.Lang.Code, ShouldEqual, "en")
			}

			if p.Lang.Code == "en" {
				english++
			}

			So(len(p.Pages), ShouldBeBetweenOrEqual, 3, 6)
			So(p.Pages[len(p.Pages)-1].Slug, ShouldEqual, "contact")
		}

		pct := func(g geo.Group) float64 { return float64(groups[g]) / total * 100 }

		Convey("the publishing country follows the 40/35/10/5/5/5 split", func() {
			So(pct(geo.GroupUS), ShouldAlmostEqual, 40, 1.5)
			So(pct(geo.GroupEU), ShouldAlmostEqual, 35, 1.5)
			So(pct(geo.GroupAU), ShouldAlmostEqual, 10, 1)
			So(pct(geo.GroupIN), ShouldAlmostEqual, 5, 1)
			So(pct(geo.GroupCN), ShouldAlmostEqual, 5, 1)
			So(pct(geo.GroupOther), ShouldAlmostEqual, 5, 1)
		})

		Convey("sites in non-English countries are English 80% of the time", func() {
			So(float64(nativeLang)/float64(nativeCapable)*100, ShouldAlmostEqual, 20, 1.5)
		})

		Convey("English-speaking countries are always English", func() {
			So(english, ShouldBeGreaterThan, total/2)
		})
	})
}

func Test_Determinism(t *testing.T) {
	Convey("Two independent service instances", t, func() {
		now := time.Date(2026, 12, 4, 15, 0, 0, 0, time.UTC)
		a := site_service.NewServiceWithClock(testConfig, clockAt(now))
		b := site_service.NewServiceWithClock(testConfig, clockAt(now))

		pa, pb := a.Profile("florist-news"), b.Profile("florist-news")

		Convey("build identical profiles and articles", func() {
			So(pa.Name, ShouldEqual, "Florist News")
			So(pa.Address.Line, ShouldEqual, pb.Address.Line)
			So(pa.Theme, ShouldResemble, pb.Theme)

			la, _ := a.Latest(pa, "", 0, 50)
			lb, _ := b.Latest(pb, "", 0, 50)
			So(la, ShouldResemble, lb)
			So(la, ShouldNotBeEmpty)
		})

		Convey("different slugs give different sites", func() {
			other := a.Profile("harbor-times")
			So(other.Address.Line, ShouldNotEqual, pa.Address.Line)
		})

		Convey("slugs are the only input (case is normalised by the controller, not here)", func() {
			So(a.Profile("a").Name, ShouldEqual, "A")
		})
	})
}

func Test_ArticlesAreStableOverTime(t *testing.T) {
	Convey("An article seen today", t, func() {
		today := time.Date(2026, 12, 4, 23, 59, 0, 0, time.UTC)
		tomorrow := today.AddDate(0, 0, 1)

		svcToday := site_service.NewServiceWithClock(testConfig, clockAt(today))
		svcTomorrow := site_service.NewServiceWithClock(testConfig, clockAt(tomorrow))

		p := svcToday.Profile("florist-news")
		latest, _ := svcToday.Latest(p, "", 0, 1)
		So(latest, ShouldNotBeEmpty)

		m := latest[0]
		full, ok := svcToday.Article(p, m.Date.Format("2006-01-02"), m.Number)
		So(ok, ShouldBeTrue)

		Convey("is still available tomorrow, unchanged and with the same date", func() {
			again, ok := svcTomorrow.Article(svcTomorrow.Profile("florist-news"), m.Date.Format("2006-01-02"), m.Number)
			So(ok, ShouldBeTrue)
			So(again.Headline, ShouldEqual, full.Headline)
			So(again.Paragraphs, ShouldResemble, full.Paragraphs)
			So(again.Published.Equal(full.Published), ShouldBeTrue)
			So(again.TitleSlug, ShouldEqual, full.TitleSlug)
		})
	})
}

func Test_ArticleWindow(t *testing.T) {
	Convey("Over a full history", t, func() {
		now := time.Date(2026, 12, 4, 23, 59, 0, 0, time.UTC)
		svc := site_service.NewServiceWithClock(testConfig, clockAt(now))

		maxSeen := 0

		for i := 0; i < 40; i++ {
			p := svc.Profile(fmt.Sprintf("window-%d", i))
			items := svc.All(p)

			perDay := map[string]int{}
			earliest := items[len(items)-1].Published
			So(earliest.After(now.AddDate(0, -4, -2)), ShouldBeTrue)

			for _, m := range items {
				perDay[m.Date.Format("2006-01-02")]++
				So(m.Published.After(now), ShouldBeFalse)
			}

			for _, n := range perDay {
				So(n, ShouldBeLessThanOrEqualTo, 10)
				maxSeen = max(maxSeen, n)
			}

			// Strictly newest first.
			for j := 1; j < len(items); j++ {
				So(items[j].Published.After(items[j-1].Published), ShouldBeFalse)
			}
		}

		So(maxSeen, ShouldEqual, 10)

		Convey("articles outside the window or in the future do not exist", func() {
			p := svc.Profile("window-1")
			_, ok := svc.Article(p, "2026-12-05", 1)
			So(ok, ShouldBeFalse)
			_, ok = svc.Article(p, "2025-01-01", 1)
			So(ok, ShouldBeFalse)
		})
	})
}

func Test_Pages(t *testing.T) {
	Convey("The contact page", t, func() {
		svc := site_service.NewServiceWithClock(testConfig, time.Now)

		for i := 0; i < 200; i++ {
			p := svc.Profile(fmt.Sprintf("contact-%d", i))
			c, ok := svc.Page(p, "contact")
			So(ok, ShouldBeTrue)
			So(c.Contact.Address, ShouldNotBeEmpty)
			So(c.Contact.Phone, ShouldStartWith, "+")
			So(strings.Contains(c.Contact.Address, "{"), ShouldBeFalse)
			So(c.Contact.Country, ShouldNotBeEmpty)
		}
	})
}

func Test_DesignVariety(t *testing.T) {
	Convey("Across many sites every design dimension varies", t, func() {
		svc := site_service.NewServiceWithClock(testConfig, time.Now)

		dims := map[string]map[string]bool{}
		combos := map[string]bool{}

		for i := 0; i < 500; i++ {
			th := svc.Profile(fmt.Sprintf("design-%d", i)).Theme

			for name, value := range map[string]string{
				"header": th.HeaderStyle, "home": th.HomeLayout, "card": th.CardStyle, "nav": th.NavStyle,
				"article": th.ArticleLayout, "image": th.CardImage, "footer": th.Footer, "heading": th.Heading,
				"density": th.Density, "quote": th.Quote, "gallery": th.Gallery, "tint": th.Tint, "ratio": th.Ratio,
			} {
				if dims[name] == nil {
					dims[name] = map[string]bool{}
				}

				dims[name][value] = true
			}

			combos[fmt.Sprintf("%+v", th)] = true
		}

		for name, values := range dims {
			So(len(values), ShouldBeGreaterThanOrEqualTo, 3)
			_ = name
		}

		So(len(dims["header"]), ShouldEqual, 6)
		So(len(dims["home"]), ShouldEqual, 8)
		So(len(combos), ShouldBeGreaterThan, 490)
	})
}

func Test_URLSchemes(t *testing.T) {
	Convey("Across many sites", t, func() {
		now := time.Date(2026, 12, 4, 23, 59, 0, 0, time.UTC)
		svc := site_service.NewServiceWithClock(testConfig, clockAt(now))

		kinds, prefixes, exts, queries := map[string]bool{}, map[string]bool{}, map[string]bool{}, 0

		for i := 0; i < 300; i++ {
			p := svc.Profile(fmt.Sprintf("urls-%d", i))
			u := p.URLs

			kinds[u.Article] = true
			prefixes[u.SectionPrefix] = true
			exts[u.Ext] = true

			if u.SectionQuery {
				queries++
			}

			items, _ := svc.Latest(p, "", 0, 20)

			for _, m := range items {
				So(m.TitleSlug, ShouldNotBeEmpty)

				// Every article ID and slug resolves back to the same article.
				byID, ok := svc.ArticleByID(p, p.ArticleNumericID(m))
				So(ok, ShouldBeTrue)
				So(byID.ID, ShouldEqual, m.ID)

				bySlug, ok := svc.ArticleBySlug(p, m.Date.Format("2006-01-02"), m.TitleSlug)
				So(ok, ShouldBeTrue)
				So(bySlug.ID, ShouldEqual, m.ID)

				path := p.ArticlePath(m)
				So(path, ShouldStartWith, "/")
				So(strings.Contains(path, "?"), ShouldEqual, u.Article == site_service.ArticleQuery)
			}
		}

		So(len(kinds), ShouldEqual, 7)
		So(len(prefixes), ShouldEqual, 6)
		So(len(exts), ShouldEqual, 3)
		So(queries, ShouldBeGreaterThan, 5)

		Convey("numeric IDs are stable over time and unique within a site", func() {
			p := svc.Profile("florist-news")
			later := site_service.NewServiceWithClock(testConfig, clockAt(now.AddDate(0, 0, 3)))

			seen := map[int]bool{}

			for _, m := range svc.All(p) {
				id := p.ArticleNumericID(m)
				So(seen[id], ShouldBeFalse)

				seen[id] = true
			}

			a, _ := svc.Latest(p, "", 0, 1)
			b, ok := later.ArticleByID(later.Profile("florist-news"), p.ArticleNumericID(a[0]))
			So(ok, ShouldBeTrue)
			So(b.Headline, ShouldEqual, a[0].Headline)
		})
	})
}

func Test_NestedSections(t *testing.T) {
	Convey("Across many sites", t, func() {
		now := time.Date(2026, 12, 4, 23, 59, 0, 0, time.UTC)
		svc := site_service.NewServiceWithClock(testConfig, clockAt(now))

		nested, flat, withSub := 0, 0, 0

		for i := 0; i < 200; i++ {
			p := svc.Profile(fmt.Sprintf("nest-%d", i))

			if len(p.Subs) == 0 {
				flat++

				continue
			}

			nested++

			for parent, subs := range p.Subs {
				So(len(subs), ShouldBeBetweenOrEqual, 2, 3)

				cat, ok := p.HasCategory(parent)
				So(ok, ShouldBeTrue)

				all, parentTotal := svc.Latest(p, cat.Key, 0, 1000)

				subTotal := 0

				for _, sub := range subs {
					path := sub.Path()
					So(path, ShouldEqual, parent+"/"+sub.Key)

					got, ok := p.HasSection(path)
					So(ok, ShouldBeTrue)
					So(got.Parent, ShouldEqual, parent)

					items, total := svc.Latest(p, path, 0, 1000)
					subTotal += total

					for _, m := range items {
						So(m.Category.Key, ShouldEqual, parent)
						So(m.Sub.Key, ShouldEqual, sub.Key)
						So(m.Section(), ShouldEqual, path)
						So(m.SectionLabel(), ShouldContainSubstring, " › ")
					}
				}

				// A parent section lists its children's articles plus its own.
				So(subTotal, ShouldBeLessThanOrEqualTo, parentTotal)

				for _, m := range all {
					if m.Sub.Key != "" {
						withSub++
					}
				}
			}

			_, ok := p.HasSection("world/nope")
			So(ok, ShouldBeFalse)
		}

		So(nested, ShouldBeBetween, 40, 110)
		So(flat, ShouldBeGreaterThan, 70)
		So(withSub, ShouldBeGreaterThan, 100)
	})
}

func Test_SiteKindsAndAuthors(t *testing.T) {
	Convey("Across many sites", t, func() {
		now := time.Date(2026, 12, 4, 23, 59, 0, 0, time.UTC)
		svc := site_service.NewServiceWithClock(testConfig, clockAt(now))

		kinds := map[string]int{}

		for i := 0; i < 300; i++ {
			p := svc.Profile(fmt.Sprintf("kind-%d", i))
			kinds[p.Kind]++

			switch p.Kind {
			case site_service.KindNews, site_service.KindPress:
				So(p.Categories, ShouldHaveLength, 1)
				So(p.Subs, ShouldBeEmpty)
				So(p.Flat(), ShouldBeTrue)

				want := "news"
				if p.Kind == site_service.KindPress {
					want = "press-releases"

					_, hasGallery := p.HasPage("gallery")
					_, hasAbout := p.HasPage("about")
					So(hasGallery, ShouldBeFalse)
					So(hasAbout, ShouldBeTrue)
				}

				So(p.Categories[0].Key, ShouldEqual, want)
				So(p.Categories[0].Label, ShouldNotBeEmpty)
			default:
				So(len(p.Categories), ShouldBeBetweenOrEqual, 4, 7)
			}

			// Every section has a writer and nobody covers everything.
			for _, c := range p.Categories {
				So(len(p.Writers(c.Key)), ShouldBeGreaterThan, 0)
			}

			if !p.Flat() {
				for _, s := range p.Staff {
					So(s.Beats, ShouldNotBeEmpty)
					So(len(s.Beats), ShouldBeLessThan, len(p.Categories))
				}
			}

			// Authors only write for their own beats.
			items, _ := svc.Latest(p, "", 0, 200)
			for _, m := range items {
				ok := false

				for _, w := range p.Writers(m.Category.Key) {
					ok = ok || w.Name == m.Author
				}

				So(ok, ShouldBeTrue)
			}
		}

		So(kinds[site_service.KindNews], ShouldBeBetween, 25, 90)
		So(kinds[site_service.KindPress], ShouldBeBetween, 15, 75)
		So(kinds[site_service.KindSections], ShouldBeGreaterThan, 150)
	})
}
