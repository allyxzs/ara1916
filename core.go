package main

import (
	"fmt"
	"math"
)

type Leftover struct {
	Name string  `json:"name"`
	G    float64 `json:"g"`
	Kind string  `json:"kind"`
}

type StockRequest struct {
	BonesG    float64    `json:"bones_g"`
	VegG      float64    `json:"veg_g"`
	WaterL    float64    `json:"water_l"`
	SimmerH   float64    `json:"simmer_h"`
	SaltPct   float64    `json:"salt_pct"`
	Leftovers []Leftover `json:"leftovers"`
}

type Row struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Note  string `json:"note"`
}

type ChartBar struct {
	Label string
	Value float64
}

type StockResult struct {
	Headline   string   `json:"headline"`
	HeroPct    float64  `json:"hero_pct"`
	HeroLabel  string   `json:"hero_label"`
	KpiValues  []string `json:"kpi_values"`
	Rows       []Row    `json:"rows"`
	YieldL     float64  `json:"yield_l"`
	Extraction float64  `json:"extraction_pct"`
	SaltG      float64  `json:"salt_g"`
	Servings   float64  `json:"servings"`
	Chart      []ChartBar `json:"-"`
}

func DemoRequest() StockRequest {
	return StockRequest{
		BonesG: 900, VegG: 500, WaterL: 3.5, SimmerH: 5, SaltPct: 0.8,
		Leftovers: []Leftover{
			{"onion skins and tops", 120, "veg"},
			{"parsley stems", 40, "herb"},
			{"leftover rice", 200, "grain"},
			{"roast chicken scraps", 300, "protein"},
		},
	}
}

func leftoverPlan(l Leftover) (string, string) {
	switch l.Kind {
	case "bone":
		return "in from the start", "Bones give body and gelatin over the full simmer."
	case "veg":
		return "first hour", "Aromatics sweeten early; long boiling turns them bitter."
	case "herb":
		return "last 20 min", "Soft herbs and stems perfume at the end, not the start."
	case "grain":
		return "last 10 min, in the soup", "Cooked grains only need reheating; earlier they burst."
	case "protein":
		return "last 15 min, in the soup", "Already-cooked meat just warms through; boiling dries it."
	}
	return "", ""
}

func BuildStock(req StockRequest) (StockResult, error) {
	if req.WaterL <= 0 || req.WaterL > 50 {
		return StockResult{}, fmt.Errorf("water_l must be 0-50")
	}
	if req.BonesG < 0 || req.VegG < 0 || req.BonesG+req.VegG <= 0 {
		return StockResult{}, fmt.Errorf("bones_g + veg_g must be positive")
	}
	if req.SimmerH <= 0 || req.SimmerH > 24 {
		return StockResult{}, fmt.Errorf("simmer_h must be 0-24")
	}
	if req.SaltPct < 0 || req.SaltPct > 3 {
		return StockResult{}, fmt.Errorf("salt_pct must be 0-3")
	}
	solids := req.BonesG + req.VegG
	for _, l := range req.Leftovers {
		if l.G < 0 {
			return StockResult{}, fmt.Errorf("leftover grams must be >= 0")
		}
		if _, note := leftoverPlan(l); note == "" {
			return StockResult{}, fmt.Errorf("unknown leftover kind %s (bone|veg|herb|grain|protein)", l.Kind)
		}
		if l.Kind == "bone" || l.Kind == "veg" {
			solids += l.G
		}
	}
	concentration := solids / (req.WaterL * 1000) * 100
	yieldL := math.Max(0.2, req.WaterL*0.86-req.SimmerH*0.05*req.WaterL)
	idealH := 1.0
	if req.BonesG > 0 {
		idealH = 6.0
	}
	extraction := math.Min(100, req.SimmerH/idealH*100*(0.7+0.3*math.Min(1, concentration/25)))
	saltG := yieldL * 1000 * req.SaltPct / 100
	servings := yieldL / 0.3
	skim := int(math.Max(1, math.Round(req.SimmerH/1.5)))
	rows := []Row{
		{"Cover and barely simmer", fmt.Sprintf("%.1f h at a lazy bubble", req.SimmerH),
			"A rolling boil emulsifies fat and clouds the stock."},
		{"Skim", fmt.Sprintf("%d times", skim), "Foam and fat off the top, first hour especially."},
		{"Concentration", fmt.Sprintf("%.0f%% solids", concentration),
			"Around 40% solids to water gives a rich, gelatinous stock."},
	}
	for _, l := range req.Leftovers {
		when, note := leftoverPlan(l)
		rows = append(rows, Row{fmt.Sprintf("%s (%.0f g)", l.Name, l.G), when, note})
	}
	rows = append(rows,
		Row{"Strain and season", fmt.Sprintf("%.0f g salt", saltG),
			"Salt at the end, after reduction, or it concentrates."},
		Row{"Cool fast", "ice bath, shallow tubs",
			"Refrigerate within 2 hours; use in 3-4 days or freeze."})
	kind := "vegetable stock"
	if req.BonesG > 0 {
		kind = "bone stock"
	}
	return StockResult{
		Headline:  fmt.Sprintf("%s — %.1f L yield, %.0f%% extraction, %.0f servings", kind, yieldL, extraction, servings),
		HeroPct:   extraction,
		HeroLabel: fmt.Sprintf("extraction %.0f%% · %.1f L from %.1f L water", extraction, yieldL, req.WaterL),
		KpiValues: []string{
			fmt.Sprintf("%.1f L", yieldL),
			fmt.Sprintf("%.0f%%", extraction),
			fmt.Sprintf("%.0f g", saltG),
			fmt.Sprintf("%.0f", servings),
		},
		Rows: rows, YieldL: yieldL, Extraction: extraction, SaltG: saltG, Servings: servings,
		Chart: []ChartBar{
			{"extraction %", extraction},
			{"concentration %", math.Min(100, concentration)},
			{"yield vs water %", yieldL / req.WaterL * 100},
			{"simmer vs ideal %", math.Min(100, req.SimmerH/idealH*100)},
		},
	}, nil
}
