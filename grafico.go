package main

import (
	"fmt"
	"html"
	"sort"
	"strings"
)

// ChartSVG renders the demo route as a terminal-green timeline,
// deterministic byte-for-byte.
func ChartSVG(milestones []Milestone) string {
	g, err := BuildGuide(milestones, "")
	if err != nil {
		return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 120"></svg>` + "\n"
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 960 480" role="img" aria-label="Internet memory timeline">` + "\n")
	b.WriteString(`<rect width="960" height="480" fill="#04120a"/><rect x="24" y="24" width="912" height="432" rx="22" fill="#071a10" stroke="#22c55e" stroke-opacity="0.45"/>` + "\n")
	b.WriteString(`<circle cx="58" cy="58" r="8" fill="#ef4444"/><circle cx="86" cy="58" r="8" fill="#facc15"/><circle cx="114" cy="58" r="8" fill="#22c55e"/>` + "\n")
	b.WriteString(`<text x="140" y="66" font-family="monospace" font-size="17" fill="#86efac">$ ara1396 guide --theme all</text>` + "\n")
	b.WriteString(fmt.Sprintf(`<text x="48" y="112" font-family="monospace" font-size="25" font-weight="700" fill="#dcfce7">ARA 1396 — Internet Memory Guide · %d stops · %d years</text>`+"\n", g.Count, g.SpanYears))
	// axis: years first..last -> x 70..890, midline y=270
	x := func(year int) float64 {
		if g.SpanYears == 0 {
			return 480
		}
		return 70 + float64(year-g.FirstYear)/float64(g.SpanYears)*820
	}
	decades := []int{}
	for d := g.FirstYear / 10 * 10; d <= g.LastYear; d += 10 {
		decades = append(decades, d)
	}
	sort.Ints(decades)
	for _, d := range decades {
		if d < g.FirstYear {
			continue
		}
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="150" x2="%.1f" y2="400" stroke="#22c55e" stroke-dasharray="4 6" opacity="0.35"/><text x="%.1f" y="428" font-family="monospace" font-size="14" fill="#4ade80">%ds</text>`+"\n", x(d), x(d), x(d)-18, d))
	}
	b.WriteString(`<line x1="70" y1="270" x2="890" y2="270" stroke="#22c55e" stroke-width="4" stroke-linecap="round"/>` + "\n")
	for i, s := range g.Stops {
		up := i%2 == 0
		ty, ly := 196.0, 238.0
		if !up {
			ty, ly = 348, 302
		}
		anchor := "middle"
		tx := x(s.Year)
		if tx < 130 {
			anchor, tx = "start", 58
		}
		if tx > 830 {
			anchor, tx = "end", 902
		}
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="270" x2="%.1f" y2="%.0f" stroke="#4ade80" stroke-width="2"/>`, x(s.Year), x(s.Year), ly))
		b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="270" r="10" fill="#04120a" stroke="#4ade80" stroke-width="4"/>`, x(s.Year)))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.0f" text-anchor="%s" font-family="monospace" font-size="17" font-weight="700" fill="#bbf7d0">%d</text>`, tx, ty, anchor, s.Year))
		title := s.Title
		if len(title) > 26 {
			title = title[:25] + "…"
		}
		dy := 22.0
		if !up {
			dy = 22
		}
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.0f" text-anchor="%s" font-family="monospace" font-size="13" fill="#86efac">%s</text>`+"\n", tx, ty+dy, anchor, html.EscapeString(title)))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
