package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1396"`) ||
		!strings.Contains(rec.Body.String(), `"porta":13960`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndGuideAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "First packet switches on") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"theme":"web","milestones":[{"year":1993,"title":"Pictures","story":"Images arrive.","tags":["web"]},{"year":1991,"title":"First page","story":"Plain text.","tags":["web"]}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/guide", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"count":2`) ||
		strings.Index(rec.Body.String(), "First page") > strings.Index(rec.Body.String(), "Pictures") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/guide", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/guide", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET /api/guide should 405")
	}
}

// i18nKeys extracts the key set of one language dictionary from pageHTML.
func i18nKeys(t *testing.T, lang string) []string {
	t.Helper()
	start := strings.Index(pageHTML, "\n"+lang+":{")
	if start < 0 {
		t.Fatalf("dictionary %s missing", lang)
	}
	rest := pageHTML[start:]
	end := strings.Index(rest, "}")
	if end < 0 {
		t.Fatalf("dictionary %s unterminated", lang)
	}
	re := regexp.MustCompile(`(?:^|[,{])([a-zA-Z]+):"`)
	var keys []string
	for _, m := range re.FindAllStringSubmatch(rest[:end], -1) {
		keys = append(keys, m[1])
	}
	sort.Strings(keys)
	return keys
}

func TestTrilingualPage(t *testing.T) {
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"ara1396-lang", "localStorage", "document.documentElement.lang"} {
		if !strings.Contains(pageHTML, want) {
			t.Fatalf("page missing %s", want)
		}
	}
	en, pt, es := i18nKeys(t, "en"), i18nKeys(t, "pt"), i18nKeys(t, "es")
	if len(en) < 15 {
		t.Fatalf("too few i18n keys: %v", en)
	}
	if strings.Join(en, ",") != strings.Join(pt, ",") ||
		strings.Join(en, ",") != strings.Join(es, ",") {
		t.Fatalf("i18n key sets differ:\nen=%v\npt=%v\nes=%v", en, pt, es)
	}
}

func TestTrilingualReadmes(t *testing.T) {
	files := []string{"README.md", "README.pt-BR.md", "README.es.md"}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, other := range files {
			if !strings.Contains(string(raw), "("+other+")") {
				t.Fatalf("%s does not link %s", f, other)
			}
		}
		for _, want := range []string{"assets/demo.gif", "assets/logo.svg",
			"assets/print.png", "assets/grafico.svg", "13960", "/api/guide"} {
			if !strings.Contains(string(raw), want) {
				t.Fatalf("%s missing %s", f, want)
			}
		}
	}
}
