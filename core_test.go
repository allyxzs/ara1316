package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoRouteChaptersHighlights(t *testing.T) {
	res, err := guide(demoItems())
	if err != nil {
		t.Fatal(err)
	}
	if res.Count != 8 || res.SpanYears != 45 {
		t.Fatalf("count/span = %d/%d", res.Count, res.SpanYears)
	}
	if res.Route[0].Title != "A chegada à cidade" || res.Route[7].Title != "Cartas de volta" {
		t.Fatalf("route ends: %s .. %s", res.Route[0].Title, res.Route[7].Title)
	}
	if res.Chapters[0].Prompt != "opening" || res.Chapters[len(res.Chapters)-1].Prompt != "closing" {
		t.Fatalf("prompts: %+v", res.Chapters)
	}
	if len(res.Highlights) != 3 || res.Highlights[0] != "O quintal das festas" {
		t.Fatalf("highlights: %v", res.Highlights)
	}
	if res.People[0].Name != "Lina" {
		t.Fatalf("top person: %+v", res.People[0])
	}
	if res.TotalMinutes <= 0 || res.LongestGap != 9 {
		t.Fatalf("minutes/gap = %d/%d", res.TotalMinutes, res.LongestGap)
	}
}

func TestRouteSortsAndGaps(t *testing.T) {
	res, err := guide([]Item{
		{Title: "B", Year: 2000, Emotion: 5},
		{Title: "A", Year: 1990, Emotion: 5},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Route[0].Title != "A" || res.Route[1].GapYears != 10 {
		t.Fatalf("route: %+v", res.Route)
	}
}

func TestValidation(t *testing.T) {
	for _, items := range [][]Item{
		{},
		{{Title: "A", Year: 2000}, {Title: "A", Year: 2001}},
		{{Title: "A", Year: 3000}},
		{{Title: "A", Year: 2000, Emotion: 11}},
	} {
		if _, err := guide(items); err == nil {
			t.Fatalf("expected error for %+v", items)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	if chartSVG() != chartSVG() || !strings.Contains(chartSVG(), "1960s") {
		t.Fatal("chart not deterministic or missing decade")
	}
}

func TestI18nSameKeysAndReadmes(t *testing.T) {
	keys := func(lang string) map[string]bool {
		out := map[string]bool{}
		for k, v := range i18n[lang] {
			if v == "" {
				t.Fatalf("empty %s.%s", lang, k)
			}
			out[k] = true
		}
		return out
	}
	en := keys("en")
	for _, lang := range []string{"pt", "es"} {
		other := keys(lang)
		if len(other) != len(en) {
			t.Fatalf("%s has %d keys, en %d", lang, len(other), len(en))
		}
		for k := range en {
			if !other[k] {
				t.Fatalf("%s missing %s", lang, k)
			}
		}
	}
	page := pageHTML()
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"ara1316-lang", "localStorage", `lang="en"`} {
		if !strings.Contains(page, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(raw), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}
