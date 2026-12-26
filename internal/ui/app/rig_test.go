package app

import (
	"strings"
	"testing"

	worded "remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
	"inkmatter/testkit"
)

// rig is the app over what is built in and the tablet it runs on. Its store
// may be changed only between a frame seen and the next tap.
type rig struct {
	*atlaskit.Rig
	store *commonkit.Kept[worded.State[application.Page]]
	boom  bool
}

func newRig(t *testing.T) *rig {
	return &rig{Rig: atlaskit.NewRig(t), store: &commonkit.Kept[worded.State[application.Page]]{}}
}

// start runs the app until the test ends.
func (r *rig) start() {
	painter := func(g layout.Geometry) Painter {
		p := paint.New(g, r.Fonts, screens.About{})
		return drawn{p, atlaskit.Says(p.Painter, r.Places), r.boom}
	}
	r.Runs(New(Deps{
		Tablet: r.Tablet(), Desk: application.Open(testkit.Sources(), r.store, r.Books, r.Log),
		Painters: loop.Painters[Painter]{Landscape: painter(layout.Landscape), Portrait: painter(layout.Portrait)},
	}))
}

// opened is the app running, showing a subject.
func opened(t *testing.T, s application.Subject) *rig {
	r := newRig(t)
	r.start()
	r.Sees("front")
	if s != application.Front {
		r.Does(atlas.Open, r.tile(s))
		page, old := map[application.Subject]string{application.Elements: "table", application.Nuclides: "towers", application.Phases: "substances", application.Materials: "families"}[s]
		if !old { // the page a further subject opens on has the subject's name
			page = strings.ToLower(s.String())
		}
		r.Sees(page)
	}
	return r
}

func (r *rig) tile(s application.Subject) int {
	for i, o := range application.Subjects {
		if o == s {
			return i
		}
	}
	r.T.Fatalf("no tile opens %v", s)
	return 0
}
