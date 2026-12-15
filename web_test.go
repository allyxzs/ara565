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
	NovoServidor().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if rec.Code != 200 || corpo["ok"] != true || corpo["agente"] != "ara565" || corpo["porta"] != float64(5650) {
		t.Errorf("health: %d %v", rec.Code, corpo)
	}
}

func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoServidor().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var r Resumo
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Abertos != 3 || r.Vencidos != 1 {
		t.Errorf("demo api: %+v", r)
	}
}

func TestAnalisarAPI(t *testing.T) {
	corpo := `{"carteira":{"cidadao":"Teste","protocolos":[{"numero":"P1","orgao":"Prefeitura","servico":"Teste","prazo":"2026-12-20","status":"aberto","documentos":[{"nome":"RG","entregue":false}]}],"beneficios":[]},"referencia":"2026-12-15"}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/analisar", strings.NewReader(corpo))
	NovoServidor().ServeHTTP(rec, req)
	var r Resumo
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if rec.Code != 200 || r.Urgentes != 1 || r.DocumentosPendentes != 1 || r.Protocolos[0].DiasRestantes != 5 {
		t.Errorf("analisar: %d %+v", rec.Code, r)
	}
	// GET no POST principal → 405; JSON inválido → 400.
	rec = httptest.NewRecorder()
	NovoServidor().ServeHTTP(rec, httptest.NewRequest("GET", "/api/analisar", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET analisar: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	NovoServidor().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar", strings.NewReader("{")))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("JSON inválido: %d", rec.Code)
	}
}

func TestPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoServidor().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	html := rec.Body.String()
	for _, trecho := range []string{"GUICHÊ 03", "SENHA", "A-001", "não garante benefício", "não substitui o órgão oficial"} {
		if !strings.Contains(html, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	rec = httptest.NewRecorder()
	NovoServidor().ServeHTTP(rec, httptest.NewRequest("GET", "/nada", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("404 esperado, veio %d", rec.Code)
	}
}
