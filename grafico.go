package main

import (
	"fmt"
	"strings"
)

func escXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}

// GraficoSVG determinístico: anéis de consistência/alinhamento/equilíbrio
// e barras por pilar, azul escuro com neon azul.
func GraficoSVG(a Analise) string {
	var b strings.Builder
	altura := 330 + len(a.Pilares)*56
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"960\" height=\"%d\" viewBox=\"0 0 960 %d\">\n", altura, altura)
	b.WriteString("<rect width=\"100%\" height=\"100%\" fill=\"#06121f\"/>\n")
	fmt.Fprintf(&b, "<text x=\"48\" y=\"56\" font-family=\"sans-serif\" font-size=\"28\" font-weight=\"bold\" fill=\"#e6f2ff\">Presença com propósito — nota %d/100</text>\n", a.Nota)
	fmt.Fprintf(&b, "<text x=\"48\" y=\"88\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#8fb6d9\">%d posts · %.1f por semana · maior pausa de %d dias</text>\n",
		a.TotalPosts, a.PostsPorSemana, a.MaiorPausaDias)
	aneis := []struct {
		rotulo string
		valor  int
		cor    string
	}{
		{"consistência", a.Consistencia, "#38bdf8"},
		{"alinhamento", a.Alinhamento, "#818cf8"},
		{"equilíbrio", a.Equilibrio, "#2dd4bf"},
	}
	for i, anel := range aneis {
		cx := 170 + i*300
		// circunferência de r=70 ≈ 440
		fmt.Fprintf(&b, "<circle cx=\"%d\" cy=\"205\" r=\"70\" fill=\"none\" stroke=\"#12314d\" stroke-width=\"16\"/>\n", cx)
		fmt.Fprintf(&b, "<circle cx=\"%d\" cy=\"205\" r=\"70\" fill=\"none\" stroke=\"%s\" stroke-width=\"16\" stroke-linecap=\"round\" stroke-dasharray=\"%d 440\" transform=\"rotate(-90 %d 205)\"/>\n",
			cx, anel.cor, 440*anel.valor/100, cx)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"218\" text-anchor=\"middle\" font-family=\"sans-serif\" font-size=\"34\" font-weight=\"bold\" fill=\"#e6f2ff\">%d%%</text>\n", cx, anel.valor)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"308\" text-anchor=\"middle\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#8fb6d9\">%s</text>\n", cx, anel.rotulo)
	}
	maximo := 1
	for _, p := range a.Pilares {
		if p.Total > maximo {
			maximo = p.Total
		}
	}
	for i, p := range a.Pilares {
		y := 356 + i*56
		fmt.Fprintf(&b, "<text x=\"48\" y=\"%d\" font-family=\"sans-serif\" font-size=\"17\" fill=\"#e6f2ff\">%s</text>\n", y+6, escXML(p.Nome))
		fmt.Fprintf(&b, "<rect x=\"240\" y=\"%d\" width=\"560\" height=\"18\" rx=\"9\" fill=\"#12314d\"/>\n", y-8)
		fmt.Fprintf(&b, "<rect x=\"240\" y=\"%d\" width=\"%d\" height=\"18\" rx=\"9\" fill=\"#38bdf8\"/>\n", y-8, 560*p.Total/maximo)
		fmt.Fprintf(&b, "<text x=\"820\" y=\"%d\" font-family=\"sans-serif\" font-size=\"16\" fill=\"#8fb6d9\">%d posts</text>\n", y+6, p.Total)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
