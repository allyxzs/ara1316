// Deterministic SVG: stops per decade (demo data).
package main

import (
	"fmt"
	"strings"
)

func chartSVG() string {
	res, _ := guide(demoItems())
	max := 1
	for _, c := range res.Chapters {
		if len(c.Stops) > max {
			max = len(c.Stops)
		}
	}
	var b strings.Builder
	h := 96 + len(res.Chapters)*38
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 720 %d\" role=\"img\" aria-label=\"Stops per decade\">\n", h)
	fmt.Fprintf(&b, "<rect width=\"720\" height=\"%d\" rx=\"24\" fill=\"#04121f\"/>\n", h)
	b.WriteString("<text x=\"24\" y=\"42\" fill=\"#f0f9ff\" font-family=\"sans-serif\" font-size=\"22\" font-weight=\"800\">ARA 1316 · Stops per decade (demo)</text>\n")
	for i, c := range res.Chapters {
		y := 70 + i*38
		w := len(c.Stops) * 420 / max
		fmt.Fprintf(&b, "<text x=\"24\" y=\"%d\" fill=\"#bae6fd\" font-family=\"sans-serif\" font-size=\"15\">%ds</text><rect x=\"120\" y=\"%d\" width=\"%d\" height=\"21\" rx=\"10\" fill=\"#38bdf8\"/><text x=\"%d\" y=\"%d\" fill=\"#f0f9ff\" font-family=\"sans-serif\" font-size=\"15\" font-weight=\"700\">%d</text>\n",
			y+17, c.Decade, y, w, 132+w, y+17, len(c.Stops))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
