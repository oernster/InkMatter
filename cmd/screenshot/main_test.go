package main

import (
	"strings"
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/screens"

	"inkmatter"
	"inkmatter/internal/ui/shot"
	"inkmatter/testkit"
)

// Every screen in both layouts over what is built in, each inspected against
// its drawing before it was kept (FR-001 to FR-048, NFR-COLOUR-002).
func TestTheScreensMatchTheirGoldens(t *testing.T) {
	about, err := screens.NewAbout(inkmatter.Manifest, inkmatter.Logo)
	if err != nil {
		t.Fatal(err)
	}
	shots, err := shot.Draw(testkit.Sources(), about, &commonkit.Log{})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range shots {
		t.Run(s.Name, func(t *testing.T) {
			t.Parallel()
			commonkit.Golden(t, strings.TrimSuffix(s.Name, ".png"), s.Image)
		})
	}
}
