package sources

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"remarkablepro-common/domain/article"
	commonkit "remarkablepro-common/testkit"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/nuclides"
	"inkmatter/internal/domain/passage"
)

// Every way a box writes a figure (FR-028, FR-031, FR-044, NFR-DIGITS-001).
func TestAFigureAsItIsWritten(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		text, remark string
		shift        int
		want         elements.Value
	}{
		{"", "", 0, elements.Value{}},
		{"no data", "", 0, elements.Value{}},
		{"1811", "", 0, elements.Value{Text: "1,811", Low: 1811}},
		{"7.874", "", 3, elements.Value{Text: "7,874", Low: 7874}},
		{"alpha-S₈: 388.36", "", 0, elements.Value{Text: "388.36", Low: 388.36, Form: "alpha-S₈"}},
		{"gray, α: 5.77", "", 0, elements.Value{Text: "5.77", Low: 5.77, Form: "α"}},
		{"~10", "", 0, elements.Value{Text: "10", Low: 10, Mark: "about"}},
		{">3", "", 0, elements.Value{Text: "3", Low: 3, Mark: "more than"}},
		{"est. 0.7", "", 0, elements.Value{Text: "0.7", Low: 0.7, Said: "estimated"}},
		{"55.845(2)", "", 0, elements.Value{Text: "55.845 ± 0.002", Low: 55.845}},
		{"132±3", "", 0, elements.Value{Text: "132 ± 3", Low: 132}},
		{"119\u2013165", "", 0, elements.Value{Text: "119 to 165", Low: 119}},
		{"8.17×10⁻²", "", 0, elements.Value{Text: "0.0817", Low: 0.0817}},
		{"325±15", "(predicted)", 0, elements.Value{Text: "325 ± 15", Low: 325, Said: "predicted"}},
		{"860.1 (calculated)", "", 0, elements.Value{Text: "860.1", Low: 860.1, Said: "calculated"}},
		{"2.33 (in +4)", "", 0, elements.Value{Text: "2.33", Low: 2.33, Form: "in +4 state"}},
		{"12\nand more", "", 0, elements.Value{Text: "12", Low: 12}},
	} {
		got, err := figure(c.text, c.remark, c.shift)
		if err != nil || got != c.want {
			t.Errorf("%q is %+v, %v", c.text, got, err)
		}
	}
	for _, bad := range []string{"abc", "12 (who knows)", "12 apples", "1.2.3\u20134.5.6", "1×10⁻⁻"} {
		if got, err := figure(bad, "", 0); !errors.Is(err, ErrSource) {
			t.Errorf("%q is taken as %+v", bad, got)
		}
	}
	for text, low := range map[string]float64{"1937": 1937, "before 5000 BC": -5000, "around 35th century BC": -3500, "": 0} {
		if got, err := year(text); err != nil || got.Low != low {
			t.Errorf("%q is the year %+v, %v", text, got, err)
		}
	}
	if _, err := year("long ago"); !errors.Is(err, ErrSource) {
		t.Error("long ago is a year")
	}
	if w, err := weight("[12.0096, 12.0116]"); err != nil || w.Text != "12.0096 to 12.0116" {
		t.Errorf("a range of weights is %+v, %v", w, err)
	}
}

// pages is a made-up table of elements, each with the least it can have.
func pages() map[string]string {
	out := map[string]string{AffinityPage: "|-\n| 1 || data-sort-value=\"1\" | 0.75 || data-sort-value=\"72\" | 72.8 ||\nMolecules", PhasesPage: "| Xb | Xc = solid\n"}
	for z := 1; z <= elements.Count; z++ {
		symbol := "X" + string(rune('a'+(z-1)%26)) // several share one, which the boxes do not mind
		out[boxPages+fmt.Sprintf("xium%d", z)] = fmt.Sprintf("{{Infobox element|number=%d|symbol=%s|name=xium%d|density gpcm3nrt=2|melting point K=1<!--no-->00|phase=gas|density gplstp=1.5}}", z, symbol, z)
		out[ConfigsPage] += "| " + symbol + " = 1s<sup>1</sup>\n"
		out[WeightsPage] += "| " + symbol + " = 1.5(1)\n"
	}
	return out
}

func TestTheElementsAreMade(t *testing.T) {
	t.Parallel()
	all, err := Elements(pages())
	if err != nil || len(all) != elements.Count {
		t.Fatalf("%d elements: %v", len(all), err)
	}
	one := all[0]
	if one.Name != "Xium1" || one.Config != "1s¹" || one.Figures[elements.Weight].Text != "1.5 ± 0.1" || one.Figures[elements.Affinity].Text != "72.8" ||
		one.Figures[elements.Melting].Text != "100" || one.Figures[elements.Density] != (elements.Value{Text: "1.5", Low: 1.5, When: standard}) {
		t.Errorf("the first is %+v", one)
	}
	for what, spoil := range map[string]func(map[string]string){
		"a box with no number": func(p map[string]string) { p[boxPages+"xium5"] = "{{Infobox element|name=x}}" },
		"a missing box":        func(p map[string]string) { delete(p, boxPages+"xium5") },
		"a missing last box":   func(p map[string]string) { delete(p, boxPages+"xium118") },
		"a strange melting": func(p map[string]string) {
			p[boxPages+"xium5"] = strings.Replace(p[boxPages+"xium5"], "100", "hot", 1) + "{{Infobox element|number=5|symbol=Xe|name=xium5|melting point K=hot}}"
		},
		"a strange sublimation": func(p map[string]string) {
			p[boxPages+"xium5"] = "{{Infobox element|number=5|symbol=Xe|name=xium5|sublimation point K=hot}}"
		},
		"a strange density": func(p map[string]string) {
			p[boxPages+"xium5"] = "{{Infobox element|number=5|symbol=Xe|name=xium5|density gpcm3nrt=heavy}}"
		},
		"no configuration":   func(p map[string]string) { p[ConfigsPage] = "" },
		"a strange weight":   func(p map[string]string) { p[WeightsPage] = "| Xa = heavy\n" },
		"a strange affinity": func(p map[string]string) { p[AffinityPage] = strings.Replace(p[AffinityPage], "72.8", "much", 1) },
	} {
		p := pages()
		spoil(p)
		if _, err := Elements(p); !errors.Is(err, ErrSource) {
			t.Errorf("%s: %v", what, err)
		}
	}
}

func TestTemplatesAreWorkedOut(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"{{val|1.5|0.2|e=3|u=K}}": "1.5±0.2×10³", "{{nowrap|a [[b|c]]}}": "a c", "2{{e|5}}": "2×10⁵", "x{{=}}y": "x=y", "a{{refn|gone}}": "a", "{{{asked|}}}b": "b",
	} {
		if got := plain(in, written); got != want {
			t.Errorf("%s is %q", in, got)
		}
	}
}

const header = "z,n,symbol,abundance,unc_a,jp,half_life,operator_hl,unc_hl,unit_hl,half_life_sec,unc_hls,decay_1,decay_1_%,decay_2,decay_2_%,decay_3,decay_3_%,atomic_mass,unc_am,me_systematics"

// tabled is a table of nuclides with some rows, whose further figures are blank but
// for the year each was found.
func tabled(rows string) []byte {
	columns, blanks := header+",discovery", ",1940"
	for _, m := range moreOf {
		columns += "," + m.name + "," + m.off
		blanks += ",,"
	}
	return []byte(columns + "\n" + strings.ReplaceAll(rows, "\n", blanks+"\n"))
}

// FR-044 and FR-045: marks and gaps are kept.
func TestTheNuclidesAreRead(t *testing.T) {
	t.Parallel()
	all, err := ReadNuclides(tabled("" +
		"6,8,C,,,0+,5700,,30,Y,179878179600,946727280,B-,100,,,,,14003241.988,0.004,N\n" +
		"6,6,C,98.94,6,0+,STABLE,,,,,,,,,,,,12000000,0,N\n" +
		"1,5,H,,,,,,,,,,,,,,,,6044955,273,Y\n"))
	if err != nil || len(all) != 3 {
		t.Fatalf("%d are read: %v", len(all), err)
	}
	c := all[0]
	if c.Life.Kind != nuclides.Timed || c.Life.Of.Of.String() != "5,700" || c.Life.Of.Up.String() != "30" || c.Decays[0].Name() != "beta minus" || c.Found != 1940 || c.Mass.Of.String() != "14.003241988" {
		t.Errorf("carbon-14 is %+v", c)
	}
	if all[1].Life.Kind != nuclides.Stable || all[1].Share.Of.String() != "98.94" || all[2].Life.Kind != nuclides.Unknown {
		t.Errorf("the others are %+v", all[1:])
	}
	for what, row := range map[string]string{
		"a strange unit":     "6,8,C,,,0+,5700,,30,W,1,1,,,,,,,1,0,N\n",
		"a strange mark":     "6,8,C,,,0+,5700,maybe,30,Y,179878179600,946727280,,,,,,,1,0,N\n",
		"no seconds":         "6,8,C,,,0+,5700,,30,Y,,1,,,,,,,1,0,N\n",
		"a doubt that lies":  "6,8,C,,,0+,5700,,30,Y,179878179600,1,,,,,,,1,0,N\n",
		"a doubt in letters": "6,8,C,,,0+,5700,,few,Y,179878179600,1,,,,,,,1,0,N\n",
		"a strange way":      "6,8,C,,,0+,STABLE,,,,,,ZZ,100,,,,,1,0,N\n",
		"no protons":         "x,8,C,,,0+,STABLE,,,,,,,,,,,,1,0,N\n",
		"a strange mass":     "6,8,C,,,0+,STABLE,,,,,,,,,,,,heavy,0,N\n",
	} {
		if _, err := ReadNuclides(tabled(row)); !errors.Is(err, ErrSource) {
			t.Errorf("%s: %v", what, err)
		}
	}
	for _, bad := range []string{"", "a,b\n1\n", "z,n\n1,2\n"} {
		if _, err := ReadNuclides([]byte(bad)); !errors.Is(err, ErrSource) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

// A page is taken at its recorded revision alone.
func TestPagesAtTheirRevisions(t *testing.T) {
	t.Parallel()
	server, _ := commonkit.Serve(t, http.StatusOK, `{"query":{"pages":[{"title":"A","revisions":[{"revid":7,"slots":{"main":{"content":"text"}}}]}]}}`)
	got, err := Pages(context.Background(), server.Client(), server.URL, map[string]int64{"A": 7})
	if err != nil || got["A"] != "text" {
		t.Errorf("%v: %v", got, err)
	}
	if _, err := Pages(context.Background(), server.Client(), server.URL, map[string]int64{"A": 8}); !errors.Is(err, ErrSource) {
		t.Errorf("another revision: %v", err)
	}
	server, _ = commonkit.Serve(t, http.StatusTeapot, "")
	if _, err := Pages(context.Background(), server.Client(), server.URL, map[string]int64{"A": 7}); err == nil {
		t.Error("a refusal is taken")
	}
}

// articles answers one article for any title.
type articles struct {
	article.Article
	err error
}

func (a articles) At(context.Context, article.Topic, int64) (article.Article, error) {
	return a.Article, a.err
}

// FR-011: a sentence that is not in its article, word for word, is told.
func TestSentencesAreHeldToTheirArticles(t *testing.T) {
	t.Parallel()
	of := map[string]passage.Passage{"Fe": {Article: "Iron", Revision: 7, Sentences: []string{"Never written."}}}
	gone := errors.New("gone")
	for what, c := range map[string]struct {
		from articles
		want error
	}{"another article": {articles{Article: article.Article{Name: "Tin"}}, ErrArticle}, "no answer": {articles{err: gone}, gone}} {
		if err := Check(context.Background(), c.from, of); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", what, err)
		}
	}
	from := articles{Article: article.Article{Name: "Iron"}}
	if err := Check(context.Background(), from, of); err == nil || !strings.HasPrefix(err.Error(), "Fe: ") {
		t.Errorf("a sentence that is not there: %v", err)
	}
	if a, err := (Pinned{from, 7}).Article(context.Background(), article.Topic{}); err != nil || a.Name != "Iron" {
		t.Errorf("%v: %v", a.Name, err)
	}
}
