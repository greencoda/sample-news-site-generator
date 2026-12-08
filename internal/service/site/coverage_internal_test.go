package site

import (
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"

	site_config "github.com/greencoda/sample-news-site-generator/internal/config/site"
	"github.com/greencoda/sample-news-site-generator/internal/service/geo"
)

func Test_location_FallsBackToUTC(t *testing.T) {
	Convey("An unknown time zone resolves to UTC", t, func() {
		s := &Service{locations: map[string]*time.Location{}}

		So(s.location("Mars/Olympus"), ShouldEqual, time.UTC)
	})
}

func Test_walk_StopsWhenAskedTo(t *testing.T) {
	Convey("walk stops as soon as the callback returns false", t, func() {
		now := time.Date(2026, 12, 4, 23, 59, 0, 0, time.UTC)
		svc := NewServiceWithClock(&site_config.Config{HistoryMonths: 4, MaxArticlesPerDay: 10}, func() time.Time { return now }).(*Service)
		p := svc.Profile("florist-news")

		calls := 0
		svc.walk(p, func(time.Time, int, int, time.Time) bool {
			calls++

			return false
		})

		So(calls, ShouldEqual, 1)
	})
}

func Test_naturalLangFor(t *testing.T) {
	Convey("English countries are always English; others sometimes use their own language", t, func() {
		var foreign geo.Country

		for _, c := range geo.Countries() {
			if c.Lang != "en" {
				foreign = c

				break
			}
		}

		So(foreign.Code, ShouldNotBeBlank)
		So(naturalLangFor("any", geo.Country{Code: "GB", Lang: "en"}), ShouldEqual, "en")

		langs := map[string]bool{}

		for i := 0; i < 200; i++ {
			langs[naturalLangFor(string(rune('a'+i%26))+string(rune('a'+i/26)), foreign)] = true
		}

		So(langs, ShouldContainKey, "en")
		So(langs, ShouldContainKey, foreign.Lang)
	})
}

func Test_slugOf_NonLatin(t *testing.T) {
	Convey("slugOf falls back to a generic slug for headlines without Latin letters", t, func() {
		So(slugOf("新闻 头条"), ShouldEqual, "article")
		So(slugOf("Hello World"), ShouldEqual, "hello-world")
	})
}

func Test_slugify_Truncates(t *testing.T) {
	Convey("slugify caps slugs at 60 characters without a trailing dash", t, func() {
		got := slugify("aaaaaaaaaa aaaaaaaaaa aaaaaaaaaa aaaaaaaaaa aaaaaaaaaa aaaaaaaaaa aaaaaaaaaa")

		So(len(got), ShouldBeLessThanOrEqualTo, 60)
		So(got[len(got)-1], ShouldNotEqual, '-')
	})
}

func Test_Options_spelledOut_JS(t *testing.T) {
	Convey("spelledOut writes the js option when it is on", t, func() {
		code, ok := Options{Country: "de", JS: true}.spelledOut()

		So(ok, ShouldBeTrue)
		So(code, ShouldEqual, "cc-de_js-on")
	})
}
