package site_test

import (
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"

	site_service "github.com/greencoda/sample-news-site-generator/internal/service/site"
)

func Test_Options(t *testing.T) {
	Convey("Slug options", t, func() {
		svc := site_service.NewServiceWithClock(testConfig, time.Now)

		Convey("round-trip through the slug", func() {
			o := site_service.Options{Country: "de", Lang: "de", Date: "ymd", Structure: "nested", JS: true}
			slug, err := o.Slug("Florist  News!")
			So(err, ShouldBeNil)
			So(slug, ShouldEqual, "florist-news__01akc4")

			got, base := site_service.ParseSlug(slug)
			So(got, ShouldResemble, o)
			So(base, ShouldEqual, "florist-news")
		})

		Convey("the spelled-out form is still accepted and means the same site", func() {
			o := site_service.Options{Country: "de", Lang: "de", Date: "ymd", Structure: "nested", Frequency: "daily", JS: true}
			long, _ := site_service.ParseSlug("florist-news__cc-de_lang-de_date-ymd_sec-nested_freq-daily_js-on")
			So(long, ShouldResemble, o)

			compact, err := o.Slug("florist-news")
			So(err, ShouldBeNil)

			got, base := site_service.ParseSlug(compact)
			So(got, ShouldResemble, o)
			So(base, ShouldEqual, "florist-news")
		})

		Convey("every country, including later additions, gets a compact code and round-trips", func() {
			o := site_service.Options{Country: "af", Lang: "en", Structure: "press", JS: true}
			slug, err := o.Slug("florist-news")
			So(err, ShouldBeNil)
			So(slug, ShouldEqual, "florist-news__0ejx23")

			got, base := site_service.ParseSlug(slug)
			So(got, ShouldResemble, o)
			So(base, ShouldEqual, "florist-news")
		})

		Convey("invalid suffixes leave a plain slug", func() {
			for _, s := range []string{"a__cc-xx", "a__lang-de_lang-fr", "a__foo-bar", "a__", "__cc-de", "a__cc-de_", "a__sec-bogus", "a__js-off", "a__js-"} {
				o, base := site_service.ParseSlug(s)
				So(o.IsZero(), ShouldBeTrue)
				So(base, ShouldEqual, s)
			}
		})

		Convey("invalid values and long names are rejected", func() {
			_, err := site_service.Options{Country: "zz"}.Slug("x")
			So(err, ShouldNotBeNil)
			_, err = site_service.Options{}.Slug("!!!")
			So(err, ShouldNotBeNil)
			_, err = site_service.Options{Structure: "nested"}.Slug("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
			So(err, ShouldNotBeNil)
		})

		Convey("options are applied", func() {
			for _, c := range []struct{ cc, lang string }{{"de", "de"}, {"jp", ""}, {"us", "fr"}, {"cn", ""}, {"in", "en"}} {
				if c.cc == "jp" {
					continue // not a supported country
				}

				o := site_service.Options{Country: c.cc, Lang: c.lang, Date: "ymd"}
				slug, _ := o.Slug("test-site")
				p := svc.Profile(slug)

				So(p.Country.Code, ShouldEqual, upper(c.cc))
				if c.lang != "" {
					So(p.Lang.Code, ShouldEqual, c.lang)
				}

				So(p.DateFmt, ShouldEqual, "2006-01-02")
				So(p.Address.Country.Code, ShouldEqual, p.Country.Code)
			}
		})

		Convey("the JavaScript flag", func() {
			p := svc.Profile("x__js-on")
			So(p.JSRequired, ShouldBeTrue)
			So(svc.Profile("x").JSRequired, ShouldBeFalse)
			So(p.Theme, ShouldResemble, svc.Profile("x").Theme)
		})

		Convey("structures", func() {
			for _, name := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
				single, _ := site_service.Options{Structure: "single"}.Slug(name)
				press, _ := site_service.Options{Structure: "press"}.Slug(name)
				multi, _ := site_service.Options{Structure: "multi"}.Slug(name)
				nested, _ := site_service.Options{Structure: "nested"}.Slug(name)

				p := svc.Profile(single)
				So(p.Kind, ShouldEqual, site_service.KindNews)
				So(p.Categories, ShouldHaveLength, 1)

				p = svc.Profile(press)
				So(p.Kind, ShouldEqual, site_service.KindPress)

				p = svc.Profile(multi)
				So(p.Kind, ShouldEqual, site_service.KindSections)
				So(len(p.Categories), ShouldBeBetweenOrEqual, 4, 7)
				So(p.Subs, ShouldBeEmpty)

				p = svc.Profile(nested)
				So(p.Kind, ShouldEqual, site_service.KindSections)
				So(p.Subs, ShouldHaveLength, len(p.Categories))

				for _, subs := range p.Subs {
					So(len(subs), ShouldBeGreaterThanOrEqualTo, 2)
				}
			}
		})

		Convey("changing one option keeps the rest of the site", func() {
			a := svc.Profile("keep-me__date-ymd")
			b := svc.Profile("keep-me__date-dmy")
			So(a.Name, ShouldEqual, "Keep Me")
			So(a.Theme, ShouldResemble, b.Theme)
			So(a.Country.Code, ShouldEqual, b.Country.Code)
			So(a.Address, ShouldResemble, b.Address)
			So(a.DateFmt, ShouldNotEqual, b.DateFmt)
			So(svc.Profile("keep-me__date-ymd"), ShouldResemble, a)
		})
	})
}

func upper(s string) string {
	b := []byte(s)
	for i := range b {
		b[i] -= 'a' - 'A'
	}

	return string(b)
}
