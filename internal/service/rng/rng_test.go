package rng_test

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/greencoda/sample-news-site-generator/internal/service/rng"
)

func Test_Source(t *testing.T) {
	Convey("With the same seed parts", t, func() {
		a, b := rng.New("site", "x"), rng.New("site", "x")

		Convey("the sequences are identical", func() {
			for i := 0; i < 100; i++ {
				So(a.Uint64(), ShouldEqual, b.Uint64())
			}
		})
	})

	Convey("Part boundaries matter", t, func() {
		So(rng.New("ab", "c").Uint64(), ShouldNotEqual, rng.New("a", "bc").Uint64())
	})

	Convey("Intn stays in range and Weighted respects weights", t, func() {
		r := rng.New("range")
		for i := 0; i < 1000; i++ {
			So(r.Intn(7), ShouldBeBetweenOrEqual, 0, 6)
		}

		counts := [2]int{}
		for i := 0; i < 10000; i++ {
			counts[r.Weighted([]int{90, 10})]++
		}

		So(counts[0], ShouldBeBetween, 8700, 9300)
	})
}

func Test_Source_Helpers(t *testing.T) {
	Convey("Intn returns 0 for non-positive bounds", t, func() {
		r := rng.New("intn")

		So(r.Intn(0), ShouldEqual, 0)
		So(r.Intn(-5), ShouldEqual, 0)
	})

	Convey("Range", t, func() {
		r := rng.New("range")

		Convey("returns lo when hi <= lo", func() {
			So(r.Range(5, 5), ShouldEqual, 5)
			So(r.Range(5, 1), ShouldEqual, 5)
		})

		Convey("stays within the inclusive bounds", func() {
			for i := 0; i < 500; i++ {
				So(r.Range(3, 6), ShouldBeBetweenOrEqual, 3, 6)
			}
		})
	})

	Convey("Float stays in [0, 1)", t, func() {
		r := rng.New("float")

		for i := 0; i < 500; i++ {
			So(r.Float(), ShouldBeBetweenOrEqual, 0.0, 0.999999999)
		}
	})

	Convey("Chance honours its probability", t, func() {
		r := rng.New("chance")

		So(r.Chance(0), ShouldBeFalse)
		So(r.Chance(1), ShouldBeTrue)
	})

	Convey("Weighted falls back to the last index when no weight is positive", t, func() {
		r := rng.New("weighted")

		So(r.Weighted([]int{0, 0}), ShouldEqual, 1)
	})

	Convey("Pick returns an element of the slice", t, func() {
		r := rng.New("pick")
		items := []string{"a", "b", "c"}

		for i := 0; i < 50; i++ {
			So(items, ShouldContain, rng.Pick(r, items))
		}
	})

	Convey("Shuffled returns a deterministic permutation", t, func() {
		got := rng.New("shuffle").Shuffled(10)

		So(got, ShouldResemble, rng.New("shuffle").Shuffled(10))
		So(got, ShouldHaveLength, 10)

		seen := map[int]bool{}
		for _, v := range got {
			seen[v] = true
		}

		So(seen, ShouldHaveLength, 10)
		So(rng.New("shuffle").Shuffled(0), ShouldBeEmpty)
	})
}
