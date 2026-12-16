// ARA 210 — Redes Sociais com Propósito.
// Núcleo local e determinístico: mede consistência, alinhamento aos pilares
// e equilíbrio do calendário editorial, e monta o plano dos próximos 7 dias.
// Nada é publicado: sem rede externa, segredos na entrada são mascarados.
package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	nomeAgente = "Redes Sociais com Propósito"
	porta      = 2100
	versao     = "1.0.0"
)

type Post struct {
	Data    string `json:"data"`
	Canal   string `json:"canal"`
	Pilar   string `json:"pilar"`
	Formato string `json:"formato"`
	Legenda string `json:"legenda"`
}

type Entrada struct {
	Objetivo      string   `json:"objetivo"`
	Pilares       []string `json:"pilares"`
	LimiteSemanal int      `json:"limite_semanal"`
	Referencia    string   `json:"referencia"` // AAAA-MM-DD, data de referência fixa
	Posts         []Post   `json:"posts"`
}

type Contagem struct {
	Nome  string `json:"nome"`
	Total int    `json:"total"`
}

type DiaPlano struct {
	Data     string `json:"data"`
	Dia      string `json:"dia"`
	Pilar    string `json:"pilar,omitempty"`
	Formato  string `json:"formato,omitempty"`
	Descanso bool   `json:"descanso"`
}

type Analise struct {
	Objetivo       string     `json:"objetivo"`
	Nota           int        `json:"nota"`
	TotalPosts     int        `json:"total_posts"`
	Consistencia   int        `json:"consistencia"` // % de semanas com publicação
	Alinhamento    int        `json:"alinhamento"`  // % de posts dentro dos pilares
	Equilibrio     int        `json:"equilibrio"`   // % de equilíbrio entre pilares
	PostsPorSemana float64    `json:"posts_por_semana"`
	MaiorPausaDias int        `json:"maior_pausa_dias"`
	SemanasAcima   int        `json:"semanas_acima_do_limite"`
	Pilares        []Contagem `json:"pilares"`
	Canais         []Contagem `json:"canais"`
	Posts          []Post     `json:"posts"`
	Plano          []DiaPlano `json:"plano_7_dias"`
	Alertas        []string   `json:"alertas"`
	Sugestoes      []string   `json:"sugestoes"`
}

var reSegredo = regexp.MustCompile(`(?i)\b(token|senha|secret|api[_-]?key|password)(\s*[:=]\s*)\S+`)

// Mascarar esconde valores de segredos sem ecoá-los.
func Mascarar(s string) string {
	return reSegredo.ReplaceAllString(s, "$1$2•••")
}

var diasSemana = []string{"domingo", "segunda", "terça", "quarta", "quinta", "sexta", "sábado"}

func segundaDaSemana(t time.Time) time.Time {
	desloc := (int(t.Weekday()) + 6) % 7 // segunda = 0
	return t.AddDate(0, 0, -desloc)
}

func contagens(mapa map[string]int) []Contagem {
	saida := make([]Contagem, 0, len(mapa))
	for nome, total := range mapa {
		saida = append(saida, Contagem{nome, total})
	}
	sort.Slice(saida, func(i, j int) bool {
		if saida[i].Total != saida[j].Total {
			return saida[i].Total > saida[j].Total
		}
		return saida[i].Nome < saida[j].Nome
	})
	return saida
}

// Analisar valida a entrada e calcula consistência, alinhamento e plano.
func Analisar(e Entrada) (Analise, error) {
	if len(e.Pilares) == 0 {
		return Analise{}, fmt.Errorf("informe ao menos um pilar de conteúdo")
	}
	if len(e.Posts) == 0 {
		return Analise{}, fmt.Errorf("informe ao menos um post já publicado ou planejado")
	}
	limite := e.LimiteSemanal
	if limite <= 0 {
		limite = 3
	}
	referencia, err := time.Parse(time.DateOnly, e.Referencia)
	if err != nil {
		return Analise{}, fmt.Errorf("referencia deve ser AAAA-MM-DD: %q", e.Referencia)
	}

	pilarValido := map[string]bool{}
	for _, p := range e.Pilares {
		pilarValido[strings.ToLower(strings.TrimSpace(p))] = true
	}

	type postDatado struct {
		Post
		quando time.Time
	}
	posts := make([]postDatado, 0, len(e.Posts))
	porPilar := map[string]int{}
	porCanal := map[string]int{}
	porSemana := map[string]int{}
	alinhados := 0
	for i, p := range e.Posts {
		quando, err := time.Parse(time.DateOnly, p.Data)
		if err != nil {
			return Analise{}, fmt.Errorf("post %d: data deve ser AAAA-MM-DD: %q", i+1, p.Data)
		}
		p.Legenda = Mascarar(p.Legenda)
		p.Pilar = strings.TrimSpace(p.Pilar)
		if pilarValido[strings.ToLower(p.Pilar)] {
			alinhados++
		}
		porPilar[p.Pilar]++
		canal := strings.TrimSpace(p.Canal)
		if canal == "" {
			canal = "(sem canal)"
		}
		porCanal[canal]++
		porSemana[segundaDaSemana(quando).Format(time.DateOnly)]++
		posts = append(posts, postDatado{p, quando})
	}
	sort.Slice(posts, func(i, j int) bool { return posts[i].quando.Before(posts[j].quando) })

	primeiro, ultimo := posts[0].quando, posts[len(posts)-1].quando
	semanas := int(segundaDaSemana(ultimo).Sub(segundaDaSemana(primeiro)).Hours()/24/7) + 1
	consistencia := len(porSemana) * 100 / semanas
	alinhamento := alinhados * 100 / len(posts)

	// Equilíbrio: 100 quando todos os pilares têm a mesma fatia.
	equilibrio := 100
	if len(e.Pilares) > 1 {
		maximo, minimo := 0, len(posts)
		for _, pilar := range e.Pilares {
			n := porPilar[pilar]
			if n > maximo {
				maximo = n
			}
			if n < minimo {
				minimo = n
			}
		}
		equilibrio = 100 - (maximo-minimo)*100/len(posts)
		if equilibrio < 0 {
			equilibrio = 0
		}
	}

	maiorPausa := 0
	for i := 1; i < len(posts); i++ {
		pausa := int(posts[i].quando.Sub(posts[i-1].quando).Hours() / 24)
		if pausa > maiorPausa {
			maiorPausa = pausa
		}
	}
	semanasAcima := 0
	for _, n := range porSemana {
		if n > limite {
			semanasAcima++
		}
	}
	nota := (consistencia*40 + alinhamento*30 + equilibrio*30) / 100

	var alertas, sugestoes []string
	if alinhamento < 100 {
		alertas = append(alertas, fmt.Sprintf("%d post(s) fora dos pilares definidos — propósito pede poda", len(posts)-alinhados))
	}
	if maiorPausa >= 10 {
		alertas = append(alertas, fmt.Sprintf("maior pausa de %d dias — consistência quebra antes do algoritmo notar", maiorPausa))
	}
	if semanasAcima > 0 {
		alertas = append(alertas, fmt.Sprintf("%d semana(s) acima do limite de %d posts — presença consciente também descansa", semanasAcima, limite))
	}
	for _, pilar := range e.Pilares {
		if porPilar[pilar] == 0 {
			alertas = append(alertas, fmt.Sprintf("pilar %q sem nenhum post", pilar))
		}
	}
	sugestoes = append(sugestoes,
		"mantenha o ritmo que cabe na sua semana real, não o da semana ideal",
		"reaproveite o post que mais conversou em outro formato antes de inventar tema novo",
		"feche cada semana revisando: o que serviu ao objetivo, o que foi só barulho?")
	if consistencia < 80 {
		sugestoes = append([]string{"reduza a frequência prometida até ela virar hábito, depois suba"}, sugestoes...)
	}

	// Plano dos próximos 7 dias: limite de posts espalhados, pilares menos
	// usados primeiro, formatos rotativos, descanso explícito.
	ordenados := append([]string{}, e.Pilares...)
	sort.Slice(ordenados, func(i, j int) bool {
		if porPilar[ordenados[i]] != porPilar[ordenados[j]] {
			return porPilar[ordenados[i]] < porPilar[ordenados[j]]
		}
		return ordenados[i] < ordenados[j]
	})
	formatos := []string{"texto", "foto", "vídeo curto", "carrossel", "pergunta"}
	diasComPost := map[int]bool{}
	for i := 0; i < limite && i < 7; i++ {
		diasComPost[i*7/limite] = true // espalha pela semana
	}
	plano := make([]DiaPlano, 0, 7)
	indicePilar := 0
	for i := 0; i < 7; i++ {
		dia := referencia.AddDate(0, 0, i+1)
		item := DiaPlano{Data: dia.Format(time.DateOnly), Dia: diasSemana[int(dia.Weekday())]}
		if diasComPost[i] {
			item.Pilar = ordenados[indicePilar%len(ordenados)]
			item.Formato = formatos[indicePilar%len(formatos)]
			indicePilar++
		} else {
			item.Descanso = true
		}
		plano = append(plano, item)
	}

	postsSaida := make([]Post, len(posts))
	for i, p := range posts {
		postsSaida[i] = p.Post
	}
	if alertas == nil {
		alertas = []string{}
	}
	return Analise{
		Objetivo:       Mascarar(strings.TrimSpace(e.Objetivo)),
		Nota:           nota,
		TotalPosts:     len(posts),
		Consistencia:   consistencia,
		Alinhamento:    alinhamento,
		Equilibrio:     equilibrio,
		PostsPorSemana: float64(len(posts)) / float64(semanas),
		MaiorPausaDias: maiorPausa,
		SemanasAcima:   semanasAcima,
		Pilares:        contagens(porPilar),
		Canais:         contagens(porCanal),
		Posts:          postsSaida,
		Plano:          plano,
		Alertas:        alertas,
		Sugestoes:      sugestoes,
	}, nil
}

// Relatorio em texto, determinístico.
func Relatorio(a Analise) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Presença com propósito — nota %d/100\n", a.Nota)
	if a.Objetivo != "" {
		fmt.Fprintf(&b, "Objetivo: %s\n", a.Objetivo)
	}
	fmt.Fprintf(&b, "Posts: %d (%.1f/semana) · consistência %d%% · alinhamento %d%% · equilíbrio %d%%\n",
		a.TotalPosts, a.PostsPorSemana, a.Consistencia, a.Alinhamento, a.Equilibrio)
	fmt.Fprintf(&b, "Maior pausa: %d dias · semanas acima do limite: %d\n\nPilares:\n", a.MaiorPausaDias, a.SemanasAcima)
	for _, p := range a.Pilares {
		fmt.Fprintf(&b, "  %-16s %d\n", p.Nome, p.Total)
	}
	b.WriteString("Canais:\n")
	for _, c := range a.Canais {
		fmt.Fprintf(&b, "  %-16s %d\n", c.Nome, c.Total)
	}
	if len(a.Alertas) > 0 {
		b.WriteString("\nAlertas:\n")
		for _, alerta := range a.Alertas {
			fmt.Fprintf(&b, "  - %s\n", alerta)
		}
	}
	b.WriteString("\nPlano dos próximos 7 dias:\n")
	for _, dia := range a.Plano {
		if dia.Descanso {
			fmt.Fprintf(&b, "  %s %-8s descanso\n", dia.Data, dia.Dia)
		} else {
			fmt.Fprintf(&b, "  %s %-8s %s (%s)\n", dia.Data, dia.Dia, dia.Pilar, dia.Formato)
		}
	}
	b.WriteString("\nSugestões:\n")
	for i, s := range a.Sugestoes {
		fmt.Fprintf(&b, "  %d. %s\n", i+1, s)
	}
	return b.String()
}
