package main

import "fmt"

// CarteiraDemo: dados fictícios fixos, referência 2026-12-15.
func CarteiraDemo() Carteira {
	return Carteira{
		Cidadao: "Cidadã de exemplo",
		Protocolos: []Protocolo{
			{Numero: "2026.004512", Orgao: "Prefeitura", Servico: "Alvará de reforma", Abertura: "2026-11-20", Prazo: "2026-12-12", Status: "aguardando_documento",
				Documentos: []Documento{{"RG e CPF", true}, {"Comprovante de residência", true}, {"Planta assinada", false}, {"ART do responsável", false}}},
			{Numero: "INSS-8841", Orgao: "INSS", Servico: "Revisão de benefício", Abertura: "2026-12-01", Prazo: "2026-12-19", Status: "em_analise",
				Documentos: []Documento{{"Documento de identidade", true}, {"Carta de concessão", true}, {"Extrato CNIS", true}}},
			{Numero: "DET-2210", Orgao: "Detran", Servico: "Renovação da CNH", Abertura: "2026-12-05", Prazo: "2027-01-10", Status: "aberto",
				Documentos: []Documento{{"CNH atual", true}, {"Exame médico", false}}},
			{Numero: "2026.003900", Orgao: "Prefeitura", Servico: "Isenção de IPTU", Abertura: "2026-10-02", Prazo: "2026-11-30", Status: "concluido",
				Documentos: []Documento{{"Escritura", true}, {"Comprovante de renda", true}}},
		},
		Beneficios: []Beneficio{
			{Nome: "Bolsa Família (exemplo)", Orgao: "Governo Federal", Situacao: "ativo", ProximaRevisao: "2027-03-01", ValorMensal: 600},
			{Nome: "Tarifa social de energia (exemplo)", Orgao: "Concessionária", Situacao: "ativo", ProximaRevisao: "2026-12-28", ValorMensal: 85.5},
			{Nome: "Auxílio transporte (exemplo)", Orgao: "Prefeitura", Situacao: "em_analise", ProximaRevisao: ""},
		},
	}
}

func RodarDemo() string {
	r, _ := Analisar(CarteiraDemo(), DataDemo)
	s := "ARA 565 — Serviços Públicos · demo (dados fictícios, referência " + DataDemo + ")\n"
	s += fmt.Sprintf("Cidadã: %s\n\nPainel de senhas (ordem sugerida de atendimento):\n", r.Cidadao)
	for _, p := range r.Protocolos {
		if p.SituacaoPrazo == "encerrado" {
			continue
		}
		s += fmt.Sprintf("  %s  %-14s %-28s prazo %s (%+d dias, %s) · documentos %d/%d\n",
			p.Senha, p.Numero, p.Servico, p.Prazo, p.DiasRestantes, p.SituacaoPrazo, p.DocumentosEntregues, p.DocumentosTotal)
		if len(p.Pendentes) > 0 {
			s += fmt.Sprintf("         pendentes: %v\n", p.Pendentes)
		}
	}
	s += fmt.Sprintf("\nProtocolos abertos: %d · vencidos: %d · urgentes (≤7 dias): %d · documentos pendentes: %d\n",
		r.Abertos, r.Vencidos, r.Urgentes, r.DocumentosPendentes)
	s += fmt.Sprintf("Próximo prazo: %s\nBenefícios ativos: %d (R$ %.2f/mês informados)\n", r.ProximoPrazo, r.BeneficiosAtivos, r.ValorMensalAtivo)
	for _, b := range r.Beneficios {
		if b.DiasParaRevisao != nil {
			s += fmt.Sprintf("  %s — %s, revisão em %s (%+d dias, %s)\n", b.Nome, b.Situacao, b.ProximaRevisao, *b.DiasParaRevisao, b.Alerta)
		} else {
			s += fmt.Sprintf("  %s — %s, sem data de revisão informada\n", b.Nome, b.Situacao)
		}
	}
	s += "\n" + Ressalva + "\n"
	return s
}
