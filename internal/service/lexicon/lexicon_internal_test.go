package lexicon

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func Test_SubLabel_ShortTable(t *testing.T) {
	Convey("SubLabel falls back to English when a language's table is too short", t, func() {
		subLabels["short"] = []string{"only one"}

		defer delete(subLabels, "short")

		l := &Lang{Code: "short"}

		So(l.SubLabel("world", "europe"), ShouldEqual, "only one")
		So(l.SubLabel("world", "asia"), ShouldEqual, "Asia")
	})
}
