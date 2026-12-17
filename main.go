package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var uiText = map[string]map[string]string{
	"en": {"title": "ARA 1396 — Internet Memory Guide", "stops": "stops", "span": "years of span",
		"reading": "min of reading", "chapter": "Chapter", "gaps": "Temporal gaps (5+ years)",
		"none": "none", "theme": "theme", "all": "all", "of": "of"},
	"pt": {"title": "ARA 1396 — Guia de Memória da Internet", "stops": "paradas", "span": "anos de arco",
		"reading": "min de leitura", "chapter": "Capítulo", "gaps": "Lacunas temporais (5+ anos)",
		"none": "nenhuma", "theme": "tema", "all": "todos", "of": "de"},
	"es": {"title": "ARA 1396 — Guía de Memoria de Internet", "stops": "paradas", "span": "años de arco",
		"reading": "min de lectura", "chapter": "Capítulo", "gaps": "Vacíos temporales (5+ años)",
		"none": "ninguno", "theme": "tema", "all": "todos", "of": "de"},
}

func printGuide(g Guide, lang string) {
	t := uiText[lang]
	theme := g.Theme
	if theme == "" {
		theme = t["all"]
	}
	fmt.Printf("$ ara1396 guide --theme %s\n", theme)
	fmt.Printf("%s (demo data, 2026-12-17)\n", t["title"])
	fmt.Printf("%d %s %s %d · %d %s (%d–%d) · %d %s · %s: %s\n",
		g.Count, t["stops"], t["of"], g.Total, g.SpanYears, t["span"],
		g.FirstYear, g.LastYear, g.ReadingMinutes, t["reading"], t["theme"], theme)
	chapter := -1
	for _, s := range g.Stops {
		if s.Decade != chapter {
			chapter = s.Decade
			fmt.Printf("\n== %s %ds ==\n", t["chapter"], chapter)
		}
		fmt.Printf("%2d. [%d] %s (%s) — %s\n", s.Order, s.Year, s.Title,
			strings.Join(s.Tags, ", "), s.Story)
	}
	fmt.Printf("\n%s: ", t["gaps"])
	if len(g.Gaps) == 0 {
		fmt.Println(t["none"])
	} else {
		parts := []string{}
		for _, gap := range g.Gaps {
			parts = append(parts, fmt.Sprintf("%d→%d (%dy)", gap.FromYear, gap.ToYear, gap.Years))
		}
		fmt.Println(strings.Join(parts, " · "))
	}
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
		if strings.HasPrefix(a, "--lang=") {
			if v := strings.TrimPrefix(a, "--lang="); v == "pt" || v == "es" {
				return v
			}
		}
	}
	return "en"
}

func themeArg(args []string) string {
	for i, a := range args {
		if a == "--theme" && i+1 < len(args) {
			return args[i+1]
		}
		if strings.HasPrefix(a, "--theme=") {
			return strings.TrimPrefix(a, "--theme=")
		}
	}
	return ""
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1396 1.0.0")
	case "demo":
		g, err := BuildGuide(DemoMilestones(), themeArg(args))
		if err != nil {
			fail(err)
		}
		printGuide(g, lang)
	case "guide", "guia":
		if len(args) < 2 || strings.HasPrefix(args[1], "--") {
			fmt.Fprintln(os.Stderr, "usage: ara1396 guide exemplo/marcos.json [--theme web] [--lang en|pt|es]")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var req guideRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fail(err)
		}
		theme := req.Theme
		if v := themeArg(args); v != "" {
			theme = v
		}
		g, err := BuildGuide(req.Milestones, theme)
		if err != nil {
			fail(err)
		}
		printGuide(g, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoMilestones())), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | guide <file.json> | grafico [out.svg] | serve | --version  [--theme web] [--lang en|pt|es]")
		os.Exit(2)
	}
}
