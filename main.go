package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func uso() {
	fmt.Printf(`ARA 210 — Redes Sociais com Propósito v%s

Uso:
  ara210 demo                        calendário fictício analisado
  ara210 analisar <arquivo.json>     analisa seus pilares e posts
  ara210 grafico [saida.svg]         anéis e pilares em SVG (padrão: assets/grafico.svg)
  ara210 serve                       página local em http://127.0.0.1:%d
  ara210 --version
`, versao, porta)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "demo":
		fmt.Print(Relatorio(analiseDemo()))
	case "analisar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara210 analisar <arquivo.json>")
			os.Exit(1)
		}
		conteudo, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "não li o arquivo:", err)
			os.Exit(1)
		}
		var entrada Entrada
		if err := json.Unmarshal(conteudo, &entrada); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			os.Exit(1)
		}
		analise, err := Analisar(entrada)
		if err != nil {
			fmt.Fprintln(os.Stderr, "entrada inválida:", err)
			os.Exit(1)
		}
		fmt.Print(Relatorio(analise))
	case "grafico":
		saida := "assets/grafico.svg"
		if len(args) > 1 {
			saida = args[1]
		}
		if err := os.WriteFile(saida, []byte(GraficoSVG(analiseDemo())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "não escrevi o gráfico:", err)
			os.Exit(1)
		}
		fmt.Println("gráfico escrito em", saida)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "--version", "-V":
		fmt.Println("ara210", versao)
	default:
		uso()
	}
}
