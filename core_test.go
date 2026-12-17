package main

import (
	"strings"
	"testing"
)

func TestDemoGuideChronological(t *testing.T) {
	g, err := BuildGuide(DemoMilestones(), "")
	if err != nil {
		t.Fatal(err)
	}
	if g.Count != 10 || g.FirstYear != 1969 || g.LastYear != 2016 || g.SpanYears != 47 {
		t.Fatalf("unexpected guide: %+v", g)
	}
	for i := 1; i < len(g.Stops); i++ {
		if g.Stops[i].Year < g.Stops[i-1].Year || g.Stops[i].Order != i+1 {
			t.Fatalf("not chronological at %d", i)
		}
	}
	if g.Stops[0].GapFromPrev != 0 || g.Stops[1].GapFromPrev != 2 {
		t.Fatal("gap_from_prev wrong")
	}
}

func TestFilterByTheme(t *testing.T) {
	g, err := BuildGuide(DemoMilestones(), "WEB")
	if err != nil {
		t.Fatal(err)
	}
	if g.Count != 6 || g.FirstYear != 1989 || g.LastYear != 2007 {
		t.Fatalf("web route: count=%d %d-%d", g.Count, g.FirstYear, g.LastYear)
	}
	for _, s := range g.Stops {
		found := false
		for _, tag := range s.Tags {
			if tag == "web" {
				found = true
			}
		}
		if !found && !strings.Contains(strings.ToLower(s.Title+s.Story), "web") {
			t.Fatalf("stop %q does not match theme", s.Title)
		}
	}
	if _, err := BuildGuide(DemoMilestones(), "no-such-theme-xyz"); err == nil {
		t.Fatal("unknown theme should error")
	}
}

func TestChaptersByDecade(t *testing.T) {
	g, _ := BuildGuide(DemoMilestones(), "")
	want := map[int]int{1960: 1, 1970: 1, 1980: 2, 1990: 3, 2000: 2, 2010: 1}
	if len(g.Chapters) != len(want) {
		t.Fatalf("chapters=%d", len(g.Chapters))
	}
	for _, c := range g.Chapters {
		if want[c.Decade] != c.Count || len(c.Titles) != c.Count {
			t.Fatalf("chapter %+v", c)
		}
	}
	if g.Chapters[3].Label != "1990s" {
		t.Fatal(g.Chapters[3].Label)
	}
}

func TestGapsAndLargest(t *testing.T) {
	g, _ := BuildGuide(DemoMilestones(), "")
	if g.LargestGap != 12 { // 1971 -> 1983
		t.Fatalf("largest gap %d", g.LargestGap)
	}
	found := false
	for _, gap := range g.Gaps {
		if gap.Years < 5 {
			t.Fatal("gap under 5 years listed")
		}
		if gap.FromYear == 1971 && gap.ToYear == 1983 && gap.Years == 12 {
			found = true
		}
	}
	if !found {
		t.Fatalf("1971->1983 gap missing: %+v", g.Gaps)
	}
}

func TestReadingTime(t *testing.T) {
	if ReadingMinutes("") != 1 || ReadingMinutes("one two three") != 1 {
		t.Fatal("minimum 1 minute")
	}
	long := strings.Repeat("word ", 361)
	if ReadingMinutes(long) != 3 { // ceil(361/180)
		t.Fatalf("got %d", ReadingMinutes(long))
	}
	g, _ := BuildGuide(DemoMilestones(), "")
	sum := 0
	for _, s := range g.Stops {
		sum += s.ReadingMinutes
	}
	if sum != g.ReadingMinutes || g.ReadingMinutes < g.Count {
		t.Fatal("reading total mismatch")
	}
}

func TestValidationAndSorting(t *testing.T) {
	if _, err := BuildGuide(nil, ""); err == nil {
		t.Fatal("empty should error")
	}
	bad := []Milestone{{Year: 1200, Title: "x", Story: "y"}}
	if _, err := BuildGuide(bad, ""); err == nil {
		t.Fatal("year range should error")
	}
	bad = []Milestone{{Year: 2000, Title: "", Story: "y"}}
	if _, err := BuildGuide(bad, ""); err == nil {
		t.Fatal("missing title should error")
	}
	unsorted := []Milestone{
		{Year: 2001, Title: "B", Story: "later", Tags: []string{"Web"}},
		{Year: 1999, Title: "A", Story: "earlier", Tags: []string{"web"}},
	}
	g, err := BuildGuide(unsorted, "web")
	if err != nil || g.Stops[0].Title != "A" || g.Tags[0].Tag != "web" || g.Tags[0].Count != 2 {
		t.Fatalf("sorting/tag normalization: %+v %v", g, err)
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoMilestones()), ChartSVG(DemoMilestones())
	if a != b || !strings.Contains(a, "1969") || !strings.Contains(a, "ara1396 guide") {
		t.Fatal("chart not deterministic / missing content")
	}
}
