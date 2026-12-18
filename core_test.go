package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDemoStock(t *testing.T) {
	res, err := BuildStock(DemoRequest())
	if err != nil {
		t.Fatal(err)
	}
	if res.YieldL < 1.5 || res.YieldL > 3.5 {
		t.Errorf("yield %.2f L out of range", res.YieldL)
	}
	if res.Extraction < 50 || res.Extraction > 100 {
		t.Errorf("extraction %.0f", res.Extraction)
	}
	if res.SaltG <= 0 || res.Servings < 4 {
		t.Errorf("salt %.0f servings %.0f", res.SaltG, res.Servings)
	}
}

func TestLongerSimmerMoreExtractionLessYield(t *testing.T) {
	short := DemoRequest()
	short.SimmerH = 2
	long := DemoRequest()
	long.SimmerH = 8
	a, _ := BuildStock(short)
	b, _ := BuildStock(long)
	if b.Extraction <= a.Extraction {
		t.Errorf("extraction should rise: %.0f vs %.0f", a.Extraction, b.Extraction)
	}
	if b.YieldL >= a.YieldL {
		t.Errorf("yield should fall: %.2f vs %.2f", a.YieldL, b.YieldL)
	}
}

func TestLeftoverTiming(t *testing.T) {
	res, _ := BuildStock(DemoRequest())
	joined := ""
	for _, r := range res.Rows {
		joined += r.Label + " " + r.Value + "\n"
	}
	if !strings.Contains(joined, "leftover rice") || !strings.Contains(joined, "last 10 min") {
		t.Errorf("rice timing missing:\n%s", joined)
	}
	if !strings.Contains(joined, "parsley stems") || !strings.Contains(joined, "last 20 min") {
		t.Errorf("herb timing missing:\n%s", joined)
	}
}

func TestVegetableStockNeedsLessTime(t *testing.T) {
	veg := StockRequest{VegG: 800, WaterL: 2, SimmerH: 1, SaltPct: 0.8}
	res, err := BuildStock(veg)
	if err != nil {
		t.Fatal(err)
	}
	if res.Extraction < 70 {
		t.Errorf("veg extraction %.0f", res.Extraction)
	}
}

func TestRejectsBadInput(t *testing.T) {
	if _, err := BuildStock(StockRequest{WaterL: 0}); err == nil {
		t.Error("zero water accepted")
	}
	bad := DemoRequest()
	bad.Leftovers = []Leftover{{"mystery", 10, "plastic"}}
	if _, err := BuildStock(bad); err == nil {
		t.Error("bad leftover kind accepted")
	}
}

func TestExampleFile(t *testing.T) {
	raw, err := os.ReadFile("exemplo/caldo.json")
	if err != nil {
		t.Fatal(err)
	}
	var req StockRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		t.Fatal(err)
	}
	if _, err := BuildStock(req); err != nil {
		t.Fatal(err)
	}
}

func TestHealthAndDemoAPI(t *testing.T) {
	for _, path := range []string{"/api/health", "/api/demo", "/"} {
		rec := httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != 200 {
			t.Errorf("%s -> %d", path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if !strings.Contains(rec.Body.String(), `"agente":"ara1916"`) {
		t.Errorf("health body %s", rec.Body.String())
	}
}

func TestTrilingualPageAndReadmes(t *testing.T) {
	for _, lang := range []string{`"en":{`, `"pt":{`, `"es":{`} {
		if !strings.Contains(pageHTML, lang) {
			t.Errorf("missing dictionary %s", lang)
		}
	}
	for _, key := range []string{"title", "subtitle", "hero", "results", "try", "tryhint", "run", "ok", "err", "limits", "k1", "k2", "k3", "k4"} {
		if c := strings.Count(pageHTML, `"`+key+`":"`); c != 3 {
			t.Errorf("key %s count %d, want 3 (en/pt/es)", key, c)
		}
	}
	if !strings.Contains(pageHTML, "localStorage") || !strings.Contains(pageHTML, "ara1916-lang") {
		t.Error("language preference not saved")
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), "README.pt-BR.md") || !strings.Contains(string(raw), "assets/demo.gif") {
			t.Errorf("%s must link translations and demo.gif", f)
		}
	}
}
