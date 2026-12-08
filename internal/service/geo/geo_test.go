package geo

import (
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/greencoda/sample-news-site-generator/internal/service/rng"
)

func Test_Country_Local(t *testing.T) {
	Convey("Given a country with native names", t, func() {
		c := Country{
			Name:          "Germany",
			Native:        "Deutschland",
			Lang:          "de",
			Streets:       []string{"Main Street"},
			StreetsNative: []string{"Hauptstrasse"},
		}
		city := City{Name: "Munich", Native: "München"}

		Convey("native values are used for the country's language", func() {
			So(c.LocalName("de"), ShouldEqual, "Deutschland")
			So(c.LocalCity(city, "de"), ShouldEqual, "München")
			So(c.LocalStreets("de"), ShouldResemble, []string{"Hauptstrasse"})
		})

		Convey("english values are used for other languages", func() {
			So(c.LocalName("en"), ShouldEqual, "Germany")
			So(c.LocalCity(city, "en"), ShouldEqual, "Munich")
			So(c.LocalStreets("en"), ShouldResemble, []string{"Main Street"})
		})

		Convey("english values are used when no native value exists", func() {
			plain := Country{Name: "Canada", Lang: "en", Streets: []string{"Maple"}}

			So(plain.LocalName("en"), ShouldEqual, "Canada")
			So(plain.LocalCity(City{Name: "Toronto"}, "en"), ShouldEqual, "Toronto")
			So(plain.LocalStreets("en"), ShouldResemble, []string{"Maple"})
		})
	})
}

func Test_Lookups(t *testing.T) {
	Convey("ByCode finds countries case-insensitively", t, func() {
		first := countries[0]

		got, ok := ByCode(strings.ToLower(first.Code))
		So(ok, ShouldBeTrue)
		So(got.Code, ShouldEqual, first.Code)

		_, ok = ByCode("does-not-exist")
		So(ok, ShouldBeFalse)
	})

	Convey("Countries returns a copy of the definitions", t, func() {
		got := Countries()
		So(got, ShouldHaveLength, len(countries))

		got[0] = Country{Code: "XX"}
		So(countries[0].Code, ShouldNotEqual, "XX")
	})

	Convey("The derived tables are populated", t, func() {
		So(AllCityNames(), ShouldNotBeEmpty)
		So(AllTimeZones(), ShouldNotBeEmpty)

		seen := map[string]bool{}
		for _, tz := range AllTimeZones() {
			So(seen[tz], ShouldBeFalse)

			seen[tz] = true
		}
	})
}

func Test_PickCountry(t *testing.T) {
	Convey("PickCountry is deterministic and always returns a known country", t, func() {
		for i := 0; i < 200; i++ {
			seed := string(rune('a' + i%26))
			a := PickCountry(rng.New(seed, itoa(i)))
			b := PickCountry(rng.New(seed, itoa(i)))

			So(a.Code, ShouldEqual, b.Code)

			_, ok := ByCode(a.Code)
			So(ok, ShouldBeTrue)
		}
	})
}

func Test_NewAddress(t *testing.T) {
	Convey("Given a country", t, func() {
		country := Country{
			Code:       "ZZ",
			Name:       "Zedland",
			Lang:       "zz",
			AddressFmt: "{num} {street}, {zip} {city} {region}",
			PostalFmt:  "NNA-AA",
			PhoneFmt:   "+9 NNN",
			Streets:    []string{"Elm Road"},
			Cities:     []City{{Name: "Zedtown", Region: "ZR", TZ: "UTC"}},
		}

		addr := NewAddress(rng.New("addr"), country, "en")

		Convey("the address is fully formatted", func() {
			So(addr.Country.Code, ShouldEqual, "ZZ")
			So(addr.City.Name, ShouldEqual, "Zedtown")
			So(addr.Line, ShouldContainSubstring, "Elm Road")
			So(addr.Line, ShouldContainSubstring, "Zedtown ZR")
			So(addr.Line, ShouldNotContainSubstring, "{")
			So(addr.Phone, ShouldStartWith, "+9 ")
		})

		Convey("it is deterministic", func() {
			So(NewAddress(rng.New("addr"), country, "en"), ShouldResemble, addr)
		})
	})

	Convey("Every defined country can produce an address", t, func() {
		for _, c := range Countries() {
			addr := NewAddress(rng.New("all", c.Code), c, c.Lang)

			So(addr.Line, ShouldNotBeBlank)
			So(addr.Line, ShouldNotContainSubstring, "{")
			So(addr.Phone, ShouldNotBeBlank)
		}
	})
}

func Test_fill(t *testing.T) {
	Convey("fill replaces N with digits, A with letters and keeps the rest", t, func() {
		got := fill(rng.New("fill"), "NA-x N")

		So(got, ShouldHaveLength, 6)
		So(got[0], ShouldBeBetweenOrEqual, '0', '9')
		So(got[1], ShouldBeBetweenOrEqual, 'A', 'Z')
		So(got[2:4], ShouldEqual, "-x")
		So(got[5], ShouldBeBetweenOrEqual, '0', '9')
	})
}

func Test_itoa(t *testing.T) {
	Convey("itoa formats non-negative integers", t, func() {
		So(itoa(0), ShouldEqual, "0")
		So(itoa(7), ShouldEqual, "7")
		So(itoa(240), ShouldEqual, "240")
	})
}

func Test_SelectableOnlyCountries(t *testing.T) {
	Convey("Japan, Russia and South Korea are selectable but never picked on their own", t, func() {
		for _, c := range []struct{ code, lang, native, english string }{
			{"jp", "ja", "日本", "Japan"}, {"ru", "ru", "Россия", "Russia"}, {"kr", "ko", "대한민국", "South Korea"},
		} {
			country, ok := ByCode(c.code)
			So(ok, ShouldBeTrue)
			So(country.Lang, ShouldEqual, c.lang)
			So(country.LocalName(c.lang), ShouldEqual, c.native)
			So(country.LocalName("en"), ShouldEqual, c.english)
			So(len(country.StreetsNative), ShouldEqual, len(country.Streets))

			for _, city := range country.Cities {
				So(city.Native, ShouldNotBeBlank)
				So(city.TZ, ShouldNotBeBlank)
			}
		}

		for i := 0; i < 3000; i++ {
			code := PickCountry(rng.New("sel", itoa(i))).Code

			So(code, ShouldNotEqual, "JP")
			So(code, ShouldNotEqual, "RU")
			So(code, ShouldNotEqual, "KR")
		}
	})

	Convey("Their addresses use native street and city names", t, func() {
		for _, code := range []string{"RU", "KR"} {
			country, _ := ByCode(code)
			addr := NewAddress(rng.New("sel-addr", code), country, country.Lang)

			So(addr.Line, ShouldNotContainSubstring, "{")
			So(addr.Line, ShouldContainSubstring, country.LocalCity(addr.City, country.Lang))
			So(addr.Phone, ShouldNotBeBlank)
		}
	})

	Convey("Japanese addresses use native street and city names", t, func() {
		jp, _ := ByCode("JP")
		addr := NewAddress(rng.New("jp-addr"), jp, "ja")

		So(addr.Line, ShouldNotContainSubstring, "{")
		So(addr.Line, ShouldContainSubstring, jp.LocalCity(addr.City, "ja"))
		So(addr.Phone, ShouldStartWith, "+81 ")
		So(len(jp.StreetsNative), ShouldEqual, len(jp.Streets))
	})
}
