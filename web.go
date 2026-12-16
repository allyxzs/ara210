package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func escreverJSON(w http.ResponseWriter, codigo int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(valor)
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina())
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": "ara210", "porta": porta})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, analiseDemo())
	})
	mux.HandleFunc("POST /api/analisar", func(w http.ResponseWriter, r *http.Request) {
		var entrada Entrada
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := dec.Decode(&entrada); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		analise, err := Analisar(entrada)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, analise)
	})
	return mux
}

func serve() error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 210 %s em http://%s (Ctrl+C para parar)\n", nomeAgente, endereco)
	return http.ListenAndServe(endereco, rotas())
}
