package main

import (
	"strings"
	"testing"
)

func TestDemoCoerente(t *testing.T) {
	a := analiseDemo()
	if a.TotalPosts != 12 {
		t.Fatalf("posts = %d, esperado 12", a.TotalPosts)
	}
	if a.Alinhamento != 100 {
		t.Fatalf("alinhamento = %d, esperado 100", a.Alinhamento)
	}
	if a.Consistencia != 100 {
		t.Fatalf("consistência = %d, esperado 100", a.Consistencia)
	}
	if a.Nota < 80 || a.Nota > 100 {
		t.Fatalf("nota fora do esperado: %d", a.Nota)
	}
	if len(a.Plano) != 7 {
		t.Fatalf("plano com %d dias", len(a.Plano))
	}
}

func TestPlanoRespeitaLimiteEDescanso(t *testing.T) {
	a := analiseDemo()
	posts, descansos := 0, 0
	for _, dia := range a.Plano {
		if dia.Descanso {
			descansos++
		} else {
			posts++
			if dia.Pilar == "" || dia.Formato == "" {
				t.Fatalf("dia de post sem pilar/formato: %+v", dia)
			}
		}
	}
	if posts != 3 || descansos != 4 {
		t.Fatalf("plano: %d posts, %d descansos (esperado 3/4)", posts, descansos)
	}
	if a.Plano[0].Data != "2026-12-17" {
		t.Fatalf("plano começa em %s", a.Plano[0].Data)
	}
}

func TestPostForaDoPilarEPausaGeramAlerta(t *testing.T) {
	a, err := Analisar(Entrada{
		Pilares: []string{"ensino"}, LimiteSemanal: 2, Referencia: "2026-12-16",
		Posts: []Post{
			{Data: "2026-11-02", Pilar: "ensino", Canal: "blog"},
			{Data: "2026-12-14", Pilar: "aleatório", Canal: "blog"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if a.Alinhamento != 50 || a.MaiorPausaDias != 42 {
		t.Fatalf("alinhamento %d, pausa %d", a.Alinhamento, a.MaiorPausaDias)
	}
	juntos := strings.Join(a.Alertas, " | ")
	if !strings.Contains(juntos, "fora dos pilares") || !strings.Contains(juntos, "pausa") {
		t.Fatalf("alertas: %s", juntos)
	}
}

func TestSemanaAcimaDoLimite(t *testing.T) {
	posts := []Post{}
	for _, dia := range []string{"2026-12-14", "2026-12-15", "2026-12-16", "2026-12-17"} {
		posts = append(posts, Post{Data: dia, Pilar: "ensino"})
	}
	a, err := Analisar(Entrada{Pilares: []string{"ensino"}, LimiteSemanal: 2, Referencia: "2026-12-18", Posts: posts})
	if err != nil {
		t.Fatal(err)
	}
	if a.SemanasAcima != 1 {
		t.Fatalf("semanas acima = %d", a.SemanasAcima)
	}
}

func TestEntradasInvalidas(t *testing.T) {
	if _, err := Analisar(Entrada{Referencia: "2026-12-16"}); err == nil {
		t.Fatal("sem pilares deveria falhar")
	}
	if _, err := Analisar(Entrada{Pilares: []string{"x"}, Referencia: "16/12/2026",
		Posts: []Post{{Data: "2026-12-16", Pilar: "x"}}}); err == nil {
		t.Fatal("referência inválida deveria falhar")
	}
	if _, err := Analisar(Entrada{Pilares: []string{"x"}, Referencia: "2026-12-16",
		Posts: []Post{{Data: "amanhã", Pilar: "x"}}}); err == nil {
		t.Fatal("data inválida deveria falhar")
	}
}

func TestSegredoMascarado(t *testing.T) {
	a, err := Analisar(Entrada{
		Objetivo: "crescer token=abc123segredo", Pilares: []string{"ensino"},
		Referencia: "2026-12-16",
		Posts:      []Post{{Data: "2026-12-16", Pilar: "ensino", Legenda: "senha: minhassenha no rascunho"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	saida := Relatorio(a) + a.Posts[0].Legenda + a.Objetivo
	if strings.Contains(saida, "abc123segredo") || strings.Contains(saida, "minhassenha") {
		t.Fatalf("segredo vazou: %s", saida)
	}
	if !strings.Contains(saida, "•••") {
		t.Fatal("máscara ausente")
	}
}

func TestGraficoEDemoDeterministicos(t *testing.T) {
	if GraficoSVG(analiseDemo()) != GraficoSVG(analiseDemo()) {
		t.Fatal("gráfico não determinístico")
	}
	if Relatorio(analiseDemo()) != Relatorio(analiseDemo()) {
		t.Fatal("relatório não determinístico")
	}
	if !strings.Contains(GraficoSVG(analiseDemo()), "consistência") {
		t.Fatal("gráfico sem anéis")
	}
}
