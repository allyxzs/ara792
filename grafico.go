package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha, deterministicamente, o tamanho de cada cópia cortada
// do molde de exemplo: três chaves de latão, uma por linguagem, com o
// comprimento proporcional às linhas geradas.
func GraficoSVG() string {
	m := SpecExemplo().Metricas()
	copias := []struct {
		rotulo string
		linhas int
		cor    string
	}{
		{"Go", m.LinhasGo, "#b8860b"},
		{"TypeScript", m.LinhasTS, "#8c6a1d"},
		{"Python", m.LinhasPy, "#d4a017"},
	}
	max := 1
	for _, c := range copias {
		if c.linhas > max {
			max = c.linhas
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="760" height="340" viewBox="0 0 760 340" font-family="Georgia,serif">` + "\n")
	b.WriteString(`<rect width="760" height="340" fill="#2b2620"/>` + "\n")
	// quadro de chaves (pegboard)
	for x := 30; x < 740; x += 36 {
		for y := 70; y < 320; y += 36 {
			fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="3" fill="#1d1915"/>`+"\n", x, y)
		}
	}
	b.WriteString(`<text x="30" y="42" font-size="24" fill="#e8d9ae">ARA 792 · cópias cortadas do molde Livraria 1.0.0</text>` + "\n")
	b.WriteString(`<text x="30" y="64" font-size="14" fill="#b8a888">comprimento da chave = linhas do cliente stub gerado</text>` + "\n")
	for i, c := range copias {
		y := 110 + i*72
		comprimento := 120 + c.linhas*420/max
		// argola
		fmt.Fprintf(&b, `<circle cx="86" cy="%d" r="26" fill="none" stroke="%s" stroke-width="9"/>`+"\n", y, c.cor)
		// haste
		fmt.Fprintf(&b, `<rect x="108" y="%d" width="%d" height="13" rx="6" fill="%s"/>`+"\n", y-6, comprimento, c.cor)
		// dentes perto da ponta
		ponta := 108 + comprimento
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="12" height="26" fill="%s"/>`+"\n", ponta-44, y+4, c.cor)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="12" height="19" fill="%s"/>`+"\n", ponta-22, y+4, c.cor)
		// etiqueta de papel
		fmt.Fprintf(&b, `<rect x="30" y="%d" width="118" height="26" rx="4" fill="#efe3c2"/>`+"\n", y+30)
		fmt.Fprintf(&b, `<text x="40" y="%d" font-size="15" fill="#4a3a14">%s · %d linhas</text>`+"\n", y+48, c.rotulo, c.linhas)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
