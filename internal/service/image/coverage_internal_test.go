package image

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	stdimage "image"

	. "github.com/smartystreets/goconvey/convey"
)

func Test_VariantCount_Fallback(t *testing.T) {
	Convey("Scenes without variants count as one illustration", t, func() {
		So(VariantCount(SceneAbstract), ShouldEqual, 1)
		So(VariantCount(ScenePortrait), ShouldEqual, 1)
		So(VariantCount("unknown"), ShouldEqual, 1)
	})
}

func Test_Encoder_Errors(t *testing.T) {
	boom := errors.New("boom")

	Convey("PNG and JPEG surface encoder errors", t, func() {
		origPNG, origJPEG := pngEncode, jpegEncode

		defer func() { pngEncode, jpegEncode = origPNG, origJPEG }()

		pngEncode = func(io.Writer, stdimage.Image) error { return boom }
		jpegEncode = func(io.Writer, stdimage.Image) error { return boom }

		data, err := PNG(Spec{Scene: SceneAbstract, Seed: "x"})
		So(err, ShouldEqual, boom)
		So(data, ShouldBeNil)

		data, err = JPEG(Spec{Scene: SceneAbstract, Seed: "x"})
		So(err, ShouldEqual, boom)
		So(data, ShouldBeNil)
	})
}

// Every variant of every scene must run in both day and night mode across many
// seeds, which exercises all of the randomised branches inside the drawers.
func Test_AllVariants_DayAndNight(t *testing.T) {
	Convey("Every variant renders in day and night mode for many seeds", t, func() {
		for scene, fns := range variants {
			for i, fn := range fns {
				for _, night := range []bool{false, true} {
					for seed := 0; seed < 6; seed++ {
						c := newCanvasFor(Spec{Scene: scene, Hue: seed * 30, Seed: fmt.Sprintf("v%d-%d", i, seed)})
						c.night = night

						fn(c)
						c.vignette()

						So(c.dc.Image().Bounds().Dx(), ShouldEqual, Width)
					}
				}
			}
		}
	})

	Convey("The portrait renders with and without every optional feature", t, func() {
		for seed := 0; seed < 60; seed++ {
			c := newCanvasFor(Spec{Scene: ScenePortrait, Hue: seed * 6, Seed: fmt.Sprintf("p%d", seed)})
			c.portrait()

			So(c.dc.Image().Bounds().Dy(), ShouldEqual, Height)
		}
	})
}

func Test_SVG(t *testing.T) {
	Convey("SVG output is a deterministic, well-formed document", t, func() {
		a := SVG(210, "news", "seed")

		So(string(a), ShouldStartWith, "<svg ")
		So(string(a), ShouldEndWith, "</svg>")
		So(string(a), ShouldContainSubstring, "linearGradient")
		So(string(SVG(210, "news", "seed")), ShouldEqual, string(a))
		So(string(SVG(210, "news", "other")), ShouldNotEqual, string(a))
	})

	Convey("Across seeds both circles and rectangles are drawn", t, func() {
		var all strings.Builder

		for i := 0; i < 20; i++ {
			all.Write(SVG(i*17, "news", fmt.Sprintf("s%d", i)))
		}

		So(all.String(), ShouldContainSubstring, "<circle")
		So(all.String(), ShouldContainSubstring, `rx="12"`)
	})
}

func Test_hsl(t *testing.T) {
	Convey("hsl covers every hue sextant", t, func() {
		for h := 0.0; h < 360; h += 30 {
			got := hsl(h, 0.8, 0.5)
			So(got[0]|got[1]|got[2], ShouldBeGreaterThan, 0)
		}

		So(hsl(0, 1, 0.5), ShouldResemble, [3]uint8{255, 0, 0})
		So(hsl(120, 1, 0.5), ShouldResemble, [3]uint8{0, 255, 0})
		So(hsl(240, 1, 0.5), ShouldResemble, [3]uint8{0, 0, 255})
		So(rgba([3]uint8{1, 2, 3}, 1), ShouldNotBeNil)
	})
}
