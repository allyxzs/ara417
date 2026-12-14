package main

import (
	"fmt"
	"strings"
)

// ChartSVG desenha a ficha-resumo do exemplo embutido: violações por peça
// (barras de metal fundido) e o paquímetro da cobertura de campos.
// Determinístico: mesma entrada, mesmo SVG, byte a byte.
func ChartSVG() string {
	rep := DemoReport()
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#2b2118"/>` + "\n")
	// tábuas da bancada
	for i := 0; i < 5; i++ {
		y := 356 + i*22
		fmt.Fprintf(&b, `<rect x="0" y="%d" width="820" height="20" fill="%s"/>`+"\n", y, []string{"#5a4028", "#63482e", "#543b25", "#5f452c", "#503722"}[i])
	}
	b.WriteString(`<text x="48" y="58" font-family="Georgia, serif" font-size="30" fill="#f3e5cf">ARA 417 — Molde</text>` + "\n")
	b.WriteString(`<text x="48" y="86" font-family="Georgia, serif" font-size="16" font-style="italic" fill="#d8b98a">A peça só sai se couber no molde.</text>` + "\n")
	fmt.Fprintf(&b, `<text x="48" y="118" font-family="monospace" font-size="14" fill="#cdb894">exemplo embutido: %d peças · %d aprovadas · %d reprovadas · %d violações</text>`+"\n",
		rep.Total, rep.Valid, rep.Invalid, rep.TotalViolations)

	maxV := 1
	for _, r := range rep.Results {
		if len(r.Violations) > maxV {
			maxV = len(r.Violations)
		}
	}
	// barras: uma peça por coluna, altura = violações
	baseY, maxH := 330, 150
	for i, r := range rep.Results {
		x := 90 + i*150
		h := 14
		if len(r.Violations) > 0 {
			h = 14 + (maxH-14)*len(r.Violations)/maxV
		}
		color := "#7fae6e" // aprovado: verde da ficha
		if !r.Valid {
			color = "#e07a2f" // reprovado: metal ainda quente
		}
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="84" height="%d" rx="6" fill="%s"/>`+"\n", x, baseY-h, h, color)
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="10" fill="#2b2118" opacity="0.35"/>`+"\n", x+42, baseY-h+22)
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="monospace" font-size="15" fill="#f3e5cf">%d</text>`+"\n", x+42, baseY-h-10, len(r.Violations))
		stamp := "APROVADO"
		if !r.Valid {
			stamp = "REPROVADO"
		}
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="monospace" font-size="12" fill="#cdb894">peça %d</text>`+"\n", x+42, baseY+22, i+1)
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="monospace" font-size="11" fill="%s">%s</text>`+"\n", x+42, baseY+40, color, stamp)
	}

	// paquímetro da cobertura
	cov := rep.Coverage
	barX, barY, barW := 90, 392, 640
	filled := int(float64(barW) * cov.Percent / 100)
	fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="13" fill="#f3e5cf">cobertura de campos: %d de %d (%s%%)</text>`+"\n",
		barX, barY-10, cov.FieldsExercised, cov.FieldsTotal, pctBR(cov.Percent))
	fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="16" rx="3" fill="#171008"/>`+"\n", barX, barY, barW)
	fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="16" rx="3" fill="#c9a227"/>`+"\n", barX, barY, filled)
	for i := 0; i <= 10; i++ {
		tx := barX + barW*i/10
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#f3e5cf" stroke-width="1" opacity="0.6"/>`+"\n", tx, barY+16, tx, barY+24)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
