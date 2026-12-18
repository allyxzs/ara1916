package main

import (
	"fmt"
	"math"
	"strings"
)

func GraficoSVG(res StockResult) string {
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 720 360\">\n")
	b.WriteString("<rect width=\"720\" height=\"360\" fill=\"#070b14\"/>\n")
	b.WriteString("<text x=\"36\" y=\"48\" fill=\"#eef4fb\" font-family=\"sans-serif\" font-size=\"26\" font-weight=\"700\">ARA 1916 — Soup and Stock Builder</text>\n")
	for i, bar := range res.Chart {
		y := 92 + i*62
		w := int(math.Max(8, math.Min(100, bar.Value)*4.6))
		fmt.Fprintf(&b, "<text x=\"36\" y=\"%d\" fill=\"#a9bccd\" font-family=\"sans-serif\" font-size=\"16\">%s</text>\n", y+20, bar.Label)
		fmt.Fprintf(&b, "<rect x=\"36\" y=\"%d\" width=\"%d\" height=\"22\" rx=\"11\" fill=\"#fb923c\"/>\n", y+28, w)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" fill=\"#eef4fb\" font-family=\"sans-serif\" font-size=\"16\" font-weight=\"700\">%.0f</text>\n", 48+w, y+45, bar.Value)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
