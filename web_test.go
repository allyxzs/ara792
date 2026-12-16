package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	rotas().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara792" || corpo["porta"] != float64(7920) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestAPIDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	rotas().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var d RelatorioDemo
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if d.Metricas.Operacoes != 5 || d.Diff.Breaking != 2 || !d.Validacao.Valida {
		t.Fatalf("demo da API inesperada: %+v", d)
	}
}

func TestAPIGerar(t *testing.T) {
	specJSON, _ := json.Marshal(SpecExemplo())
	corpo := `{"spec":` + string(specJSON) + `,"linguagem":"todos"}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/gerar", strings.NewReader(corpo))
	rotas().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("gerar status %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Validacao Validacao         `json:"validacao"`
		Codigos   map[string]string `json:"codigos"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.Validacao.Valida || !strings.Contains(resp.Codigos["go"], "package cliente") ||
		!strings.Contains(resp.Codigos["ts"], "export class Cliente") ||
		!strings.Contains(resp.Codigos["py"], "class Cliente:") {
		t.Fatalf("códigos inesperados: %+v", resp.Validacao)
	}
	// GET não pode
	rec2 := httptest.NewRecorder()
	rotas().ServeHTTP(rec2, httptest.NewRequest("GET", "/api/gerar", nil))
	if rec2.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /api/gerar deveria ser 405, foi %d", rec2.Code)
	}
}

func TestAPIDiff(t *testing.T) {
	antes, _ := json.Marshal(SpecExemplo())
	depois, _ := json.Marshal(SpecExemploV2())
	corpo := `{"antes":` + string(antes) + `,"depois":` + string(depois) + `}`
	rec := httptest.NewRecorder()
	rotas().ServeHTTP(rec, httptest.NewRequest("POST", "/api/diff", strings.NewReader(corpo)))
	var d Diff
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if d.Adicionadas != 1 || d.Removidas != 1 || d.Breaking != 2 {
		t.Fatalf("diff da API inesperado: %+v", d)
	}
}

func TestPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	rotas().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("página status %d", rec.Code)
	}
	html := rec.Body.String()
	for _, trecho := range []string{"Fábrica de chaves", "Quadro de moldes", "listarLivros", "Bancada de corte", "/api/gerar"} {
		if !strings.Contains(html, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
}
