package fit

import (
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/screens"

	"inkmatter"
	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
)

// FR-010: what About says of the atlas and its sources ends above Back, with a
// blank strip between them.
func TestAboutEndsAboveBack(t *testing.T) {
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkmatter.Manifest, Logo: inkmatter.Logo, Subtitle: application.Subtitle, Version: inkmatter.Version,
		Licence: inkmatter.Licence, Address: inkmatter.LicenceAddress, Credits: paint.Credits,
	})
	if err != nil {
		t.Fatal(err)
	}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		f.About(paint.New(layout.For(l), f.Fonts, info.About).Painter, info.About)
	})
}
