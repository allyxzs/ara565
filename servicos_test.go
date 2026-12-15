package main

import (
	"strings"
	"testing"
)

func TestSituacaoPrazo(t *testing.T) {
	casos := []struct {
		dias   int
		status string
		quer   string
	}{{-3, "aberto", "vencido"}, {0, "aberto", "vence_hoje"}, {7, "em_analise", "urgente"},
		{8, "aberto", "no_prazo"}, {-3, "concluido", "encerrado"}, {2, "indeferido", "encerrado"}}
	for _, c := range casos {
		if got := SituacaoPrazo(c.dias, c.status); got != c.quer {
			t.Errorf("SituacaoPrazo(%d,%q)=%q, quer %q", c.dias, c.status, got, c.quer)
		}
	}
}

func TestDemoResumo(t *testing.T) {
	r, err := Analisar(CarteiraDemo(), DataDemo)
	if err != nil {
		t.Fatal(err)
	}
	if r.Abertos != 3 || r.Vencidos != 1 || r.Urgentes != 1 || r.DocumentosPendentes != 3 {
		t.Errorf("resumo inesperado: %+v", r)
	}
	if r.ProximoPrazo != "2026-12-12" || r.BeneficiosAtivos != 2 || r.ValorMensalAtivo != 685.5 {
		t.Errorf("prazo/benefícios: %s %d %.2f", r.ProximoPrazo, r.BeneficiosAtivos, r.ValorMensalAtivo)
	}
	// Fila: vencido primeiro.
	if len(r.Fila) != 3 || !strings.HasPrefix(r.Fila[0], "A-001 · 2026.004512") {
		t.Errorf("fila inesperada: %v", r.Fila)
	}
	alvara := r.Protocolos[0]
	if alvara.DiasRestantes != -3 || alvara.Completude != 50 || len(alvara.Pendentes) != 2 {
		t.Errorf("alvará: %+v", alvara)
	}
	if r.Beneficios[1].Alerta != "revisao_proxima" || *r.Beneficios[1].DiasParaRevisao != 13 {
		t.Errorf("tarifa social: %+v", r.Beneficios[1])
	}
	if !strings.Contains(r.Ressalva, "não garante benefício") {
		t.Error("ressalva ausente no resumo")
	}
}

func TestErrosValidacao(t *testing.T) {
	if _, err := Analisar(CarteiraDemo(), "15/12/2026"); err == nil {
		t.Error("referência inválida deveria falhar")
	}
	semNumero := Carteira{Protocolos: []Protocolo{{Prazo: "2026-12-20"}}}
	if _, err := Analisar(semNumero, DataDemo); err == nil {
		t.Error("protocolo sem número deveria falhar")
	}
	prazoAntes := Carteira{Protocolos: []Protocolo{{Numero: "X1", Abertura: "2026-12-10", Prazo: "2026-12-01", Status: "aberto"}}}
	if _, err := Analisar(prazoAntes, DataDemo); err == nil {
		t.Error("prazo anterior à abertura deveria falhar")
	}
	if _, err := LerCarteira([]byte("{quebrado")); err == nil {
		t.Error("JSON quebrado deveria falhar")
	}
}

func TestDemoDeterministica(t *testing.T) {
	a, b := RodarDemo(), RodarDemo()
	if a != b {
		t.Error("demo não determinística")
	}
	for _, trecho := range []string{"A-001", "vencidos: 1", "documentos pendentes: 3", "não substitui o órgão oficial"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("demo sem %q", trecho)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := GraficoSVG()
	if g != GraficoSVG() || !strings.HasPrefix(g, "<svg") || !strings.Contains(g, "SENHA A-001") {
		t.Error("gráfico inesperado")
	}
}

func TestSenha(t *testing.T) {
	if Senha(0) != "A-001" || Senha(2) != "A-003" || Senha(100) != "B-001" {
		t.Errorf("senhas: %s %s %s", Senha(0), Senha(2), Senha(100))
	}
}
