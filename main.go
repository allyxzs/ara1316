// ARA 1316 Personal Archive Guide CLI:
// demo | guide <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var titles = map[string]string{
	"en": "ARA 1316 — Personal Archive Guide (demo, 2026-12-17)",
	"pt": "ARA 1316 — Guia de Arquivos Pessoais (demo, 2026-12-17)",
	"es": "ARA 1316 — Guía de Archivos Personales (demo, 2026-12-17)",
}

func show(res Result, lang string) {
	title, ok := titles[lang]
	if !ok {
		title = titles["en"]
	}
	fmt.Println(title)
	for _, s := range res.Route {
		star := ""
		if s.Highlight {
			star = " *"
		}
		fmt.Printf("- %d %-24s %s · %d min%s [%s]\n", s.Year, s.Title, s.Place, s.Minutes, star,
			strings.Join(s.People, ", "))
	}
	for _, c := range res.Chapters {
		fmt.Printf("  chapter %ds (%s): %s\n", c.Decade, c.Prompt, strings.Join(c.Stops, " > "))
	}
	fmt.Printf("%d stops · span %d years · %d minutes to tell · longest gap %d years · highlights %s\n",
		res.Count, res.SpanYears, res.TotalMinutes, res.LongestGap, strings.Join(res.Highlights, ", "))
}

func main() {
	args := os.Args[1:]
	lang := "en"
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			lang = args[i+1]
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1316 1.0.0")
	case "demo":
		res, _ := guide(demoItems())
		show(res, lang)
	case "guide", "guiar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1316 guide exemplo/arquivo.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(raw, &in); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		res, err := guide(in.Items)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		show(res, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(chartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		serve()
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | guide <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
