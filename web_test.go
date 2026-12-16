package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	servidor := httptest.NewServer(rotas())
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var saude map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&saude); err != nil {
		t.Fatal(err)
	}
	if saude["ok"] != true || saude["agente"] != "ara210" || saude["porta"] != float64(2100) {
		t.Fatalf("health inesperado: %v", saude)
	}

	resp2, err := http.Get(servidor.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	var analise Analise
	if err := json.NewDecoder(resp2.Body).Decode(&analise); err != nil {
		t.Fatal(err)
	}
	if analise.TotalPosts != 12 || len(analise.Plano) != 7 {
		t.Fatalf("demo inesperada: %+v", analise)
	}
}

func TestPostAnalisarEPagina(t *testing.T) {
	servidor := httptest.NewServer(rotas())
	defer servidor.Close()

	corpo := `{"objetivo":"testar","pilares":["ensino"],"limite_semanal":2,"referencia":"2026-12-16","posts":[{"data":"2026-12-14","canal":"blog","pilar":"ensino","formato":"texto","legenda":"oi"}]}`
	resp, err := http.Post(servidor.URL+"/api/analisar", "application/json", strings.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST = %d", resp.StatusCode)
	}

	resp2, err := http.Post(servidor.URL+"/api/analisar", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusBadRequest {
		t.Fatalf("POST inválido = %d", resp2.StatusCode)
	}

	resp3, err := http.Get(servidor.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp3.Body.Close()
	buf := make([]byte, 8192)
	n, _ := resp3.Body.Read(buf)
	if !strings.Contains(string(buf[:n]), "Calendário editorial") {
		t.Fatal("página sem calendário editorial")
	}
}
