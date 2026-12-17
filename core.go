package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Milestone is local metadata supplied by the user. The agent never
// fetches the Source (or any URL): it only organizes what it is given.
type Milestone struct {
	Year   int      `json:"year"`
	Title  string   `json:"title"`
	Story  string   `json:"story"`
	Tags   []string `json:"tags"`
	Source string   `json:"source,omitempty"` // local note, e.g. archive.example — never fetched
}

type Stop struct {
	Order          int      `json:"order"`
	Year           int      `json:"year"`
	Title          string   `json:"title"`
	Story          string   `json:"story"`
	Tags           []string `json:"tags"`
	Source         string   `json:"source,omitempty"`
	Decade         int      `json:"decade"`
	GapFromPrev    int      `json:"gap_from_prev_years"`
	ReadingMinutes int      `json:"reading_minutes"`
}

type Chapter struct {
	Decade int      `json:"decade"`
	Label  string   `json:"label"` // e.g. "1990s"
	Count  int      `json:"count"`
	Years  []int    `json:"years"`
	Titles []string `json:"titles"`
}

type Gap struct {
	FromYear  int    `json:"from_year"`
	ToYear    int    `json:"to_year"`
	Years     int    `json:"years"`
	FromTitle string `json:"from_title"`
	ToTitle   string `json:"to_title"`
}

type TagCount struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

type Guide struct {
	Agent          string     `json:"agent"`
	Date           string     `json:"date"`
	Theme          string     `json:"theme"`
	Total          int        `json:"total_milestones"`
	Count          int        `json:"count"`
	FirstYear      int        `json:"first_year"`
	LastYear       int        `json:"last_year"`
	SpanYears      int        `json:"span_years"`
	ReadingMinutes int        `json:"reading_minutes"`
	LargestGap     int        `json:"largest_gap_years"`
	Stops          []Stop     `json:"stops"`
	Chapters       []Chapter  `json:"chapters"`
	Gaps           []Gap      `json:"gaps"` // silences of 5+ years, chronological
	Tags           []TagCount `json:"tags"`
}

// ReadingMinutes estimates reading time at 180 words/minute, minimum 1.
func ReadingMinutes(text string) int {
	words := len(strings.Fields(text))
	m := int(math.Ceil(float64(words) / 180.0))
	if m < 1 {
		m = 1
	}
	return m
}

func normalize(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func matchesTheme(m Milestone, theme string) bool {
	if theme == "" {
		return true
	}
	for _, t := range m.Tags {
		if normalize(t) == theme {
			return true
		}
	}
	return strings.Contains(normalize(m.Title), theme) ||
		strings.Contains(normalize(m.Story), theme)
}

// BuildGuide filters milestones by theme, sorts them chronologically and
// assembles the guided route: stops, chapters by decade, temporal gaps
// and estimated reading time.
func BuildGuide(milestones []Milestone, theme string) (Guide, error) {
	if len(milestones) == 0 {
		return Guide{}, fmt.Errorf("no milestones")
	}
	theme = normalize(theme)
	var picked []Milestone
	for _, m := range milestones {
		if m.Year < 1800 || m.Year > 2100 {
			return Guide{}, fmt.Errorf("year out of range (1800-2100): %d", m.Year)
		}
		if strings.TrimSpace(m.Title) == "" || strings.TrimSpace(m.Story) == "" {
			return Guide{}, fmt.Errorf("milestone %d needs title and story", m.Year)
		}
		if matchesTheme(m, theme) {
			tags := make([]string, 0, len(m.Tags))
			for _, t := range m.Tags {
				if t = normalize(t); t != "" {
					tags = append(tags, t)
				}
			}
			m.Tags = tags
			picked = append(picked, m)
		}
	}
	if len(picked) == 0 {
		return Guide{}, fmt.Errorf("no milestones match theme %q", theme)
	}
	sort.SliceStable(picked, func(i, j int) bool {
		if picked[i].Year != picked[j].Year {
			return picked[i].Year < picked[j].Year
		}
		return picked[i].Title < picked[j].Title
	})

	g := Guide{Agent: "ara1396", Date: "2026-12-17", Theme: theme,
		Total: len(milestones), Count: len(picked),
		FirstYear: picked[0].Year, LastYear: picked[len(picked)-1].Year,
		Stops: []Stop{}, Chapters: []Chapter{}, Gaps: []Gap{}, Tags: []TagCount{}}
	g.SpanYears = g.LastYear - g.FirstYear

	tagCounts := map[string]int{}
	chapterAt := map[int]int{}
	for i, m := range picked {
		gap := 0
		if i > 0 {
			gap = m.Year - picked[i-1].Year
			if gap > g.LargestGap {
				g.LargestGap = gap
			}
			if gap >= 5 {
				g.Gaps = append(g.Gaps, Gap{picked[i-1].Year, m.Year, gap,
					picked[i-1].Title, m.Title})
			}
		}
		rm := ReadingMinutes(m.Title + " " + m.Story)
		g.ReadingMinutes += rm
		decade := m.Year / 10 * 10
		g.Stops = append(g.Stops, Stop{Order: i + 1, Year: m.Year, Title: m.Title,
			Story: m.Story, Tags: m.Tags, Source: m.Source, Decade: decade,
			GapFromPrev: gap, ReadingMinutes: rm})
		if idx, ok := chapterAt[decade]; ok {
			g.Chapters[idx].Count++
			g.Chapters[idx].Years = append(g.Chapters[idx].Years, m.Year)
			g.Chapters[idx].Titles = append(g.Chapters[idx].Titles, m.Title)
		} else {
			chapterAt[decade] = len(g.Chapters)
			g.Chapters = append(g.Chapters, Chapter{Decade: decade,
				Label: fmt.Sprintf("%ds", decade), Count: 1,
				Years: []int{m.Year}, Titles: []string{m.Title}})
		}
		for _, t := range m.Tags {
			tagCounts[t]++
		}
	}
	for t, c := range tagCounts {
		g.Tags = append(g.Tags, TagCount{t, c})
	}
	sort.Slice(g.Tags, func(i, j int) bool {
		if g.Tags[i].Count != g.Tags[j].Count {
			return g.Tags[i].Count > g.Tags[j].Count
		}
		return g.Tags[i].Tag < g.Tags[j].Tag
	})
	return g, nil
}

// DemoMilestones is a fictional, fixed, offline set of local metadata.
// Sources use .example domains and are never fetched.
func DemoMilestones() []Milestone {
	return []Milestone{
		{1969, "First packet switches on", "Two distant machines exchange a short message over a packet-switched network, and the idea of a network of networks leaves the paper.", []string{"network"}, "archive.example/arpanet"},
		{1971, "The @ sign finds a job", "Electronic mail gets its familiar address format, and people start writing to machines as if writing to neighbours.", []string{"communication", "network"}, "archive.example/mail"},
		{1983, "One protocol to talk", "A common protocol suite becomes the shared language of the young network, so different machines can finally hold the same conversation.", []string{"network"}, "archive.example/protocols"},
		{1989, "A proposal for linked documents", "A researcher proposes hypertext over the network: documents that point at each other, readable from anywhere.", []string{"web"}, "archive.example/proposal"},
		{1991, "The first page goes live", "The first web page explains what the web is, in plain text, on a single server — a museum piece you can still picture.", []string{"web"}, "archive.example/first-page"},
		{1993, "Pictures join the text", "A graphical browser puts images inside the page, and the web stops looking like a terminal and starts looking like a magazine.", []string{"web"}, "archive.example/browser"},
		{1998, "Search becomes a front door", "Search engines learn to rank the exploding web, and typing a question replaces remembering an address.", []string{"search", "web"}, "archive.example/search"},
		{2004, "Profiles and feeds", "Social networks turn the web into a place where people publish themselves, one profile and one feed at a time.", []string{"social", "web"}, "archive.example/social"},
		{2007, "The web fits in a pocket", "A phone with a real browser makes the network an everyday companion, always on and always nearby.", []string{"mobile", "web"}, "archive.example/mobile"},
		{2016, "Machines start answering", "Assistants and automated feeds begin to summarise, recommend and reply, changing who — or what — tells the story.", []string{"search", "social"}, "archive.example/assistants"},
	}
}
