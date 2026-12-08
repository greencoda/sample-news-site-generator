package image_test

import (
	"bytes"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	stdimage "image"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/greencoda/sample-news-site-generator/internal/service/image"
)

func Test_Scenes(t *testing.T) {
	scenes := append([]string{image.ScenePortrait, image.SceneAbstract}, image.CategoryScenes...)

	Convey("Every scene renders a valid, deterministic PNG and JPEG", t, func() {
		for _, scene := range scenes {
			spec := image.Spec{Scene: scene, Hue: 210, Seed: "site/2026-12-01-1"}

			a, err := image.PNG(spec)
			So(err, ShouldBeNil)

			cfg, err := png.DecodeConfig(bytes.NewReader(a))
			So(err, ShouldBeNil)
			So(cfg.Width, ShouldEqual, image.Width)
			So(cfg.Height, ShouldEqual, image.Height)

			b, _ := image.PNG(spec)
			So(bytes.Equal(a, b), ShouldBeTrue)

			other, _ := image.PNG(image.Spec{Scene: scene, Hue: 210, Seed: "site/2026-12-01-2"})
			So(bytes.Equal(a, other), ShouldBeFalse)

			j, err := image.JPEG(spec)
			So(err, ShouldBeNil)

			_, err = jpeg.Decode(bytes.NewReader(j))
			So(err, ShouldBeNil)
		}
	})

	Convey("Every illustration variant exists and the seed picks between them", t, func() {
		for _, scene := range image.CategoryScenes {
			So(image.VariantCount(scene), ShouldBeGreaterThanOrEqualTo, 2)

			distinct := map[string]bool{}

			for i := 0; i < 12; i++ {
				data, err := image.PNG(image.Spec{Scene: scene, Hue: 40, Seed: "variety/" + string(rune('a'+i))})
				So(err, ShouldBeNil)

				distinct[string(data)] = true
			}

			So(len(distinct), ShouldEqual, 12)
		}
	})

	Convey("Rendering is fast enough to do on demand", t, func() {
		start := time.Now()
		for _, scene := range scenes {
			_, _ = image.PNG(image.Spec{Scene: scene, Hue: 100, Seed: "timing"})
		}

		So(time.Since(start)/time.Duration(len(scenes)), ShouldBeLessThan, 250*time.Millisecond)
	})
}

// Set DUMP_IMAGES=<dir> to write one PNG per scene for eyeballing.
func Test_DumpScenes(t *testing.T) {
	dir := os.Getenv("DUMP_IMAGES")
	if dir == "" {
		t.Skip("DUMP_IMAGES not set")
	}

	_ = stdimage.Rect

	for _, scene := range []string{image.SceneScience, image.SceneBusiness, image.SceneSports, image.SceneOpinion} {
		for i := 0; i < 6; i++ {
			data, err := image.PNG(image.Spec{Scene: scene, Hue: 30 + i*55, Seed: "v" + string(rune('a'+i))})
			if err != nil {
				t.Fatal(err)
			}

			_ = os.WriteFile(filepath.Join(dir, "var-"+scene+"-"+string(rune('a'+i))+".png"), data, 0o644)
		}
	}
}
