package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/infrastructure/statefile"
	commonkit "remarkablepro-common/testkit"

	"inkmatter/internal/application"
	"inkmatter/testkit"
)

// oldState is a file as InkMatter 1.2 wrote it, before the desk was shared.
const oldState = `{"Format":1,"State":{"Bookmarks":[{"Subject":9,"Elements":{"View":0,"Element":0,"Also":0,"Property":0},"Nuclides":{"View":0,"Z":0,"N":0,"LeastZ":0,"LeastN":0,"PassedTenths":0},"Phases":{"View":0,"Of":0,"Set":[{"Digits":0,"Places":0},{"Digits":0,"Places":0},{"Digits":0,"Places":0}],"Worked":0,"Warm":false,"Figure":0,"ByName":false},"Materials":{"View":0,"Of":0,"Also":0,"Family":0,"Whole":false,"By":0},"Superconductors":{"View":0,"Of":0,"Family":0},"Spectra":{"View":0,"Of":0,"ByName":false,"Typed":""},"Crystals":{"View":0,"Form":0},"Electromagnetism":{"View":0,"Found":0},"Extremes":{"View":0,"Of":0},"Molecules":{"View":0,"Of":0,"Family":0,"Side":false}},{"Subject":5,"Elements":{"View":0,"Element":0,"Also":0,"Property":0},"Nuclides":{"View":0,"Z":0,"N":0,"LeastZ":0,"LeastN":0,"PassedTenths":0},"Phases":{"View":0,"Of":0,"Set":[{"Digits":0,"Places":0},{"Digits":0,"Places":0},{"Digits":0,"Places":0}],"Worked":0,"Warm":false,"Figure":0,"ByName":false},"Materials":{"View":0,"Of":0,"Also":0,"Family":0,"Whole":false,"By":0},"Superconductors":{"View":0,"Of":0,"Family":0},"Spectra":{"View":0,"Of":0,"ByName":false,"Typed":""},"Crystals":{"View":0,"Form":0},"Electromagnetism":{"View":0,"Found":0},"Extremes":{"View":0,"Of":0},"Molecules":{"View":0,"Of":0,"Family":0,"Side":false}},{"Subject":3,"Elements":{"View":0,"Element":0,"Also":0,"Property":0},"Nuclides":{"View":0,"Z":0,"N":0,"LeastZ":0,"LeastN":0,"PassedTenths":0},"Phases":{"View":2,"Of":1,"Set":[{"Digits":29815,"Places":2},{"Digits":1,"Places":-5},{"Digits":0,"Places":0}],"Worked":2,"Warm":true,"Figure":0,"ByName":false},"Materials":{"View":0,"Of":0,"Also":0,"Family":0,"Whole":false,"By":0},"Superconductors":{"View":0,"Of":0,"Family":0},"Spectra":{"View":0,"Of":0,"ByName":false,"Typed":""},"Crystals":{"View":0,"Form":0},"Electromagnetism":{"View":0,"Found":0},"Extremes":{"View":0,"Of":0},"Molecules":{"View":0,"Of":0,"Family":0,"Side":false}},{"Subject":1,"Elements":{"View":1,"Element":6,"Also":0,"Property":8},"Nuclides":{"View":0,"Z":0,"N":0,"LeastZ":0,"LeastN":0,"PassedTenths":0},"Phases":{"View":0,"Of":0,"Set":[{"Digits":0,"Places":0},{"Digits":0,"Places":0},{"Digits":0,"Places":0}],"Worked":0,"Warm":false,"Figure":0,"ByName":false},"Materials":{"View":0,"Of":0,"Also":0,"Family":0,"Whole":false,"By":0},"Superconductors":{"View":0,"Of":0,"Family":0},"Spectra":{"View":0,"Of":0,"ByName":false,"Typed":""},"Crystals":{"View":0,"Form":0},"Electromagnetism":{"View":0,"Found":0},"Extremes":{"View":0,"Of":0},"Molecules":{"View":0,"Of":0,"Family":0,"Side":false}}],"Written":["material-c60"],"Tools":{"Tool":0,"Pen":0,"Thickness":1,"Lighter":1,"Hue":0,"HighlighterHue":6,"Rubber":1}}}`

// FR-006: the bookmarks of a reader who has the app are still there and the file is
// written again as it was.
func TestAStateKeptBeforeIsRead(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte(oldState), 0o600); err != nil {
		t.Fatal(err)
	}
	store := statefile.New[atlas.State[application.Page]](path, stateFormat)
	log := &commonkit.Log{}
	d := application.Open(testkit.Sources(), store, &commonkit.Notebooks[string]{}, log)
	rows, _ := d.Bookmarks()
	var names []string
	for _, r := range rows {
		names = append(names, r.Name)
	}
	if got := strings.Join(names, "; "); got != "Ice under pressure; Superconductors by temperature; Nitrogen at one temperature; Carbon" {
		t.Errorf("its bookmarks: %s", got)
	}
	d.Return(2)
	if !d.ThePath().Warm {
		t.Error("the path is not as it was left")
	}

	state, err := store.Read()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Write(state); err != nil {
		t.Fatal(err)
	}
	again, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != oldState {
		t.Errorf("written again as %s", again)
	}
}
