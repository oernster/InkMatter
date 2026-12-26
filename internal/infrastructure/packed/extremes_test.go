package packed

import (
	"errors"
	"testing"
	"testing/fstest"

	"inkmatter/internal/domain/extremes"
)

// FR-180: ice, helium, carbon and silica are built in; ice comes first.
func TestTheExtremesBuiltIn(t *testing.T) {
	t.Parallel()
	d := loaded(t)
	if len(d.Extremes.Of) != 4 {
		t.Fatalf("%d substances", len(d.Extremes.Of))
	}
	for i, key := range []string{"ice", "helium", "carbon", "silica"} {
		if d.Extremes.Of[i].Key != key {
			t.Errorf("number %d is %s, not %s", i, d.Extremes.Of[i].Key, key)
		}
	}
}

func TestABadExtremesFileIsRefused(t *testing.T) {
	t.Parallel()
	if _, err := readExtremes([]byte(`{`)); err == nil {
		t.Error("half a file is read")
	}
	if _, err := readExtremes([]byte(`{}`)); !errors.Is(err, extremes.ErrAtlas) {
		t.Errorf("nothing in it: %v", err)
	}
}

func TestTheFluidsAreReadAlone(t *testing.T) {
	t.Parallel()
	raw, err := files.ReadFile("data/" + FluidsFile)
	if err != nil {
		t.Fatal(err)
	}
	if all, err := ReadFluids(fstest.MapFS{FluidsFile: {Data: raw}}); err != nil || len(all) == 0 {
		t.Errorf("%d fluids: %v", len(all), err)
	}
	if _, err := ReadFluids(fstest.MapFS{}); err == nil {
		t.Error("no file is read")
	}
}
