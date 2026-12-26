package fit

import (
	"image"
	"image/color"
	"testing"

	"inkmatter"
	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
)

// FR-010: what About says of the atlas and its sources ends above Back, with a
// blank strip between them.
func TestAboutEndsAboveBack(t *testing.T) {
	t.Parallel()
	// strip is shorter than a line is tall, so no line can pass it unseen.
	const strip = 25
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkmatter.Manifest, Logo: inkmatter.Logo, Subtitle: application.Subtitle, Version: inkmatter.Version,
		Licence: inkmatter.Licence, Address: inkmatter.LicenceAddress, Credits: paint.Credits,
	})
	if err != nil {
		t.Fatal(err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		img := paint.New(g, fonts, info.About).About(info.About)
		back := g.AboutBack
		above := image.Rect(0, back.Min.Y-strip, img.Bounds().Dx(), back.Min.Y)
		if !blank(img, above) {
			t.Errorf("%s: words reach Back at %v", g.Layout, back)
		}
	}
}

func blank(img *image.RGBA, r image.Rectangle) bool {
	white := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if img.RGBAAt(x, y) != white {
				return false
			}
		}
	}
	return true
}
