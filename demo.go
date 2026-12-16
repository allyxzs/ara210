package main

// Demo determinística: perfil fictício de uma ceramista, referência fixa.
func entradaDemo() Entrada {
	return Entrada{
		Objetivo:      "Vender peças autorais e ensinar cerâmica para iniciantes (perfil fictício)",
		Pilares:       []string{"bastidores", "ensino", "peças"},
		LimiteSemanal: 3,
		Referencia:    "2026-12-16",
		Posts: []Post{
			{Data: "2026-11-16", Canal: "instagram", Pilar: "bastidores", Formato: "foto", Legenda: "Forno aberto: a fornada de novembro"},
			{Data: "2026-11-18", Canal: "instagram", Pilar: "ensino", Formato: "carrossel", Legenda: "3 erros de quem começa no torno"},
			{Data: "2026-11-20", Canal: "threads", Pilar: "peças", Formato: "texto", Legenda: "Xícaras novas na loja"},
			{Data: "2026-11-23", Canal: "instagram", Pilar: "bastidores", Formato: "vídeo curto", Legenda: "Esmaltando ao som do ateliê"},
			{Data: "2026-11-25", Canal: "instagram", Pilar: "ensino", Formato: "vídeo curto", Legenda: "Como centralizar a argila"},
			{Data: "2026-11-30", Canal: "threads", Pilar: "ensino", Formato: "pergunta", Legenda: "Qual peça você faria primeiro?"},
			{Data: "2026-12-02", Canal: "instagram", Pilar: "peças", Formato: "foto", Legenda: "Coleção maré, peça a peça"},
			{Data: "2026-12-07", Canal: "instagram", Pilar: "bastidores", Formato: "foto", Legenda: "Segunda de argila reciclada"},
			{Data: "2026-12-09", Canal: "instagram", Pilar: "ensino", Formato: "carrossel", Legenda: "Tempos de secagem sem rachadura"},
			{Data: "2026-12-11", Canal: "threads", Pilar: "peças", Formato: "texto", Legenda: "Últimas peças do ano"},
			{Data: "2026-12-14", Canal: "instagram", Pilar: "bastidores", Formato: "vídeo curto", Legenda: "Embalando encomendas de dezembro"},
			{Data: "2026-12-16", Canal: "instagram", Pilar: "ensino", Formato: "pergunta", Legenda: "Dúvidas de fim de ano: manda aí"},
		},
	}
}

func analiseDemo() Analise {
	a, err := Analisar(entradaDemo())
	if err != nil {
		panic(err)
	}
	return a
}
