package sections

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/view"
)

var update = flag.Bool("update", false, "rewrite the pinned section dumps")

// contentW and contentH are the room of a section beside the nav and under
// the top bar.
const contentW = 844

var contentH = 720 - core.DefaultSizes().Toolbar

func layoutDump(ctx *core.Ctx, node view.Node) string {
	view.Layout(ctx, node, contentW, contentH)
	return view.Dump(node)
}

func TestSectionDumps(t *testing.T) {
	if len(Sections) == 0 {
		t.Fatal("no sections")
	}
	for _, section := range Sections {
		t.Run(section.ID, func(t *testing.T) {
			showcase, ctx, _ := newTestShowcase(t)
			open(t, showcase, ctx, section.ID)
			got := layoutDump(ctx, showcase.SectionView(ctx))
			path := filepath.Join("testdata", "dump", section.ID+".txt")
			if *update {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("dump differs from %s (rerun with -update):\n%s", path, got)
			}
		})
	}
}
