package image

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// DUMP_VARIANTS=<dir> writes one PNG per (scene, variant) for eyeballing.
func Test_DumpVariants(t *testing.T) {
	dir := os.Getenv("DUMP_VARIANTS")
	if dir == "" {
		t.Skip("DUMP_VARIANTS not set")
	}

	for scene, fns := range variants {
		for i, fn := range fns {
			for _, night := range []bool{false, true} {
				c := newCanvasFor(Spec{Scene: scene, Hue: 20 + i*70, Seed: fmt.Sprintf("dump%d", i)})
				c.night = night
				fn(c)
				c.vignette()

				name := fmt.Sprintf("%s-%d-%v.png", scene, i, night)
				if err := c.dc.SavePNG(filepath.Join(dir, name)); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}
