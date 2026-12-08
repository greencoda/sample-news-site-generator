package geo

import (
	"testing"
	"time"

	_ "time/tzdata" // the zones are checked against the embedded database

	. "github.com/smartystreets/goconvey/convey"

	"github.com/greencoda/sample-news-site-generator/internal/service/rng"
)

func Test_WorldCountries(t *testing.T) {
	Convey("The world list covers the countries beyond the core list", t, func() {
		So(len(worldCountries), ShouldBeGreaterThan, 150)
		So(len(Countries()), ShouldEqual, len(coreCountries)+len(worldCountries))

		for _, c := range worldCountries {
			So(c.Group, ShouldEqual, GroupExtra)
		}
	})

	Convey("Every country has a name, streets and cities, and every city a valid time zone", t, func() {
		for _, c := range Countries() {
			So(c.Name, ShouldNotBeBlank)
			So(c.Streets, ShouldNotBeEmpty)
			So(c.Cities, ShouldNotBeEmpty)

			for _, city := range c.Cities {
				_, err := time.LoadLocation(city.TZ)
				So(err, ShouldBeNil)
			}
		}
	})

	Convey("Codes and names are unique", t, func() {
		codes, names := map[string]bool{}, map[string]bool{}

		for _, c := range Countries() {
			So(codes[c.Code], ShouldBeFalse)
			So(names[c.Name], ShouldBeFalse)

			codes[c.Code], names[c.Name] = true, true
		}
	})

	Convey("PickCountry never picks a world country on its own", t, func() {
		for i := 0; i < 3000; i++ {
			So(PickCountry(rng.New("world-sel", itoa(i))).Group, ShouldNotEqual, GroupExtra)
		}
	})
}
