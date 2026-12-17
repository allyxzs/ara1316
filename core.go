// ARA 1316 Personal Archive Guide core: story route + decade chapters.
// Pure and offline; it only organizes summaries the user provides.
package main

import (
	"fmt"
	"sort"
	"strings"
)

const referenceYear = 2026

type Item struct {
	Title   string   `json:"title"`
	Year    int      `json:"year"`
	Place   string   `json:"place"`
	People  []string `json:"people"`
	Themes  []string `json:"themes"`
	Emotion float64  `json:"emotion"`
	Summary string   `json:"summary"`
}
type Input struct {
	Items []Item `json:"items"`
}
type Stop struct {
	Item
	GapYears int  `json:"gap_years"`
	Decade   int  `json:"decade"`
	Minutes  int  `json:"minutes"`
	Highlight bool `json:"highlight"`
}
type Chapter struct {
	Decade int      `json:"decade"`
	Stops  []string `json:"stops"`
	Prompt string   `json:"prompt"`
}
type Count struct {
	Name  string `json:"name"`
	Items int    `json:"items"`
}
type Result struct {
	Count        int       `json:"count"`
	SpanYears    int       `json:"span_years"`
	TotalMinutes int       `json:"total_minutes"`
	Route        []Stop    `json:"route"`
	Chapters     []Chapter `json:"chapters"`
	Highlights   []string  `json:"highlights"`
	People       []Count   `json:"people"`
	Places       []Count   `json:"places"`
	Themes       []Count   `json:"themes"`
	LongestGap   int       `json:"longest_gap"`
}

func demoItems() []Item {
	return []Item{
		{Title: "A chegada à cidade", Year: 1968, Place: "Porto Azul", People: []string{"Lina", "Tomás"}, Themes: []string{"migration", "work"}, Emotion: 9, Summary: "Lina e Tomás descem do trem com duas malas, um mapa dobrado e o endereço de uma pensão perto do porto, decididos a ficar."},
		{Title: "O primeiro emprego", Year: 1971, Place: "Porto Azul", People: []string{"Tomás"}, Themes: []string{"work"}, Emotion: 6, Summary: "Tomás entra na oficina do porto e guarda o primeiro holerite dentro do caderno de capa dura."},
		{Title: "A casa do quintal", Year: 1976, Place: "Bairro das Flores", People: []string{"Lina", "Tomás", "Rita"}, Themes: []string{"house", "family"}, Emotion: 8, Summary: "A família compra a casa do quintal grande, planta uma mangueira e fotografa a primeira refeição na varanda."},
		{Title: "O quintal das festas", Year: 1984, Place: "Bairro das Flores", People: []string{"Lina", "Rita", "Paulo"}, Themes: []string{"family", "celebration"}, Emotion: 10, Summary: "Aniversários, casamentos e domingos de rede fazem do quintal o coração da família por uma década inteira."},
		{Title: "Cartas de longe", Year: 1992, Place: "Serra Alta", People: []string{"Rita", "Lina"}, Themes: []string{"migration", "letters"}, Emotion: 7, Summary: "Rita muda para a serra e troca cartas semanais com a mãe, contando do frio, do trabalho e da saudade."},
		{Title: "A oficina vira escola", Year: 2001, Place: "Porto Azul", People: []string{"Tomás", "Paulo"}, Themes: []string{"work", "teaching"}, Emotion: 8, Summary: "Aposentado, Tomás ensina marcenaria a jovens do bairro na mesma oficina onde começou."},
		{Title: "O álbum da mangueira", Year: 2009, Place: "Bairro das Flores", People: []string{"Rita", "Paulo", "Lina"}, Themes: []string{"family", "memory"}, Emotion: 9, Summary: "Os netos montam um álbum com fotos tiradas sob a mangueira em cada década da casa."},
		{Title: "Cartas de volta", Year: 2013, Place: "Bairro das Flores", People: []string{"Rita", "Lina"}, Themes: []string{"letters", "memory"}, Emotion: 9, Summary: "Rita relê as cartas antigas com a mãe e grava as histórias que faltavam entre uma carta e outra."},
	}
}

func validate(items []Item) error {
	if len(items) == 0 {
		return fmt.Errorf("expected {items:[...]} with at least one item")
	}
	seen := map[string]bool{}
	for _, it := range items {
		if strings.TrimSpace(it.Title) == "" {
			return fmt.Errorf("item title required")
		}
		if seen[it.Title] {
			return fmt.Errorf("duplicate title: %s", it.Title)
		}
		seen[it.Title] = true
		if it.Year < 1500 || it.Year > referenceYear {
			return fmt.Errorf("%s: year out of range", it.Title)
		}
		if it.Emotion < 0 || it.Emotion > 10 {
			return fmt.Errorf("%s: emotion must be 0-10", it.Title)
		}
	}
	return nil
}

func counts(values []string) []Count {
	m := map[string]int{}
	for _, v := range values {
		m[v]++
	}
	out := make([]Count, 0, len(m))
	for k, c := range m {
		out = append(out, Count{k, c})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Items != out[j].Items {
			return out[i].Items > out[j].Items
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func guide(items []Item) (Result, error) {
	if err := validate(items); err != nil {
		return Result{}, err
	}
	sorted := append([]Item(nil), items...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Year != sorted[j].Year {
			return sorted[i].Year < sorted[j].Year
		}
		return sorted[i].Title < sorted[j].Title
	})
	// Highlights: top 3 by emotion (ties keep route order).
	ranked := append([]Item(nil), sorted...)
	sort.SliceStable(ranked, func(i, j int) bool { return ranked[i].Emotion > ranked[j].Emotion })
	highlightSet := map[string]bool{}
	var highlights []string
	for i := 0; i < len(ranked) && i < 3; i++ {
		highlightSet[ranked[i].Title] = true
		highlights = append(highlights, ranked[i].Title)
	}
	res := Result{Count: len(sorted), Highlights: highlights}
	var people, places, themes []string
	chapterIdx := map[int]int{}
	for i, it := range sorted {
		gap := 0
		if i > 0 {
			gap = it.Year - sorted[i-1].Year
		}
		if gap > res.LongestGap {
			res.LongestGap = gap
		}
		words := len(strings.Fields(it.Summary))
		minutes := 2 + (words+89)/90
		res.TotalMinutes += minutes
		decade := it.Year / 10 * 10
		res.Route = append(res.Route, Stop{Item: it, GapYears: gap, Decade: decade,
			Minutes: minutes, Highlight: highlightSet[it.Title]})
		if idx, ok := chapterIdx[decade]; ok {
			res.Chapters[idx].Stops = append(res.Chapters[idx].Stops, it.Title)
		} else {
			chapterIdx[decade] = len(res.Chapters)
			res.Chapters = append(res.Chapters, Chapter{Decade: decade, Stops: []string{it.Title}})
		}
		people = append(people, it.People...)
		if it.Place != "" {
			places = append(places, it.Place)
		}
		themes = append(themes, it.Themes...)
	}
	res.SpanYears = sorted[len(sorted)-1].Year - sorted[0].Year
	for i := range res.Chapters {
		switch {
		case i == 0:
			res.Chapters[i].Prompt = "opening"
		case i == len(res.Chapters)-1:
			res.Chapters[i].Prompt = "closing"
		case len(res.Chapters[i].Stops) >= 2:
			res.Chapters[i].Prompt = "turning"
		default:
			res.Chapters[i].Prompt = "echo"
		}
	}
	res.People = counts(people)
	res.Places = counts(places)
	res.Themes = counts(themes)
	return res, nil
}
