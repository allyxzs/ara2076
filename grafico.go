package main

import "fmt"

func GraficoSVG() string {
	r := Demo()
	h := 80 + len(r.Goods)*46
	max := 1.0
	for _, g := range r.Goods {
		if g.Gross > max {
			max = g.Gross
		}
	}
	bars := ""
	for i, g := range r.Goods {
		y := 56 + i*46
		bars += fmt.Sprintf(
			"<text x=\"24\" y=\"%d\" fill=\"#e8eef7\" font-family=\"monospace\" font-size=\"14\">%s</text>"+
				"<rect x=\"190\" y=\"%d\" width=\"430\" height=\"22\" rx=\"11\" fill=\"#ffffff\" opacity=\".08\"/>"+
				"<rect x=\"190\" y=\"%d\" width=\"%.1f\" height=\"22\" rx=\"11\" fill=\"#a3e635\"/>"+
				"<text x=\"634\" y=\"%d\" fill=\"#a3e635\" font-family=\"monospace\" font-size=\"14\">%.0f</text>",
			y+17, g.Name, y, y, g.Gross/max*430, y+17, g.Gross)
	}
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 %d\">"+
		"<rect width=\"760\" height=\"%d\" rx=\"18\" fill=\"#0b0f17\"/>"+
		"<text x=\"24\" y=\"34\" fill=\"#f5f7fb\" font-family=\"monospace\" font-size=\"17\">ARA 2076 · virtual goods gross by item</text>%s</svg>\n",
		h, h, bars)
}
