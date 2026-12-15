package main

import (
	"fmt"
	"strings"
)

// GraficoSVG: dias restantes de cada protocolo aberto da demo (determinístico).
func GraficoSVG() string {
	r, _ := Analisar(CarteiraDemo(), DataDemo)
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="440" viewBox="0 0 820 440" role="img" aria-label="Prazos dos protocolos da demo do ARA 565">` + "\n")
	b.WriteString(`<rect width="820" height="440" fill="#f4efe2"/>` + "\n")
	b.WriteString(`<rect x="40" y="28" width="740" height="64" rx="8" fill="#123528"/>` + "\n")
	b.WriteString(`<text x="64" y="56" font-family="monospace" font-size="24" fill="#ffb000">SENHA A-001 · GUICHÊ 03</text>` + "\n")
	b.WriteString(`<text x="64" y="80" font-family="monospace" font-size="13" fill="#cfe3d6">ARA 565 — Serviços Públicos · prazos da demo (referência 2026-12-15)</text>` + "\n")
	y := 140
	// Eixo zero em x=430; escala 6 px/dia, clamp -30..+45.
	b.WriteString(`<line x1="430" y1="120" x2="430" y2="330" stroke="#8a7a5c" stroke-width="2"/>` + "\n")
	b.WriteString(`<text x="418" y="352" font-family="monospace" font-size="12" fill="#5c4f38">hoje</text>` + "\n")
	for _, p := range r.Protocolos {
		if p.SituacaoPrazo == "encerrado" {
			continue
		}
		cor := "#1e7a4c"
		if p.SituacaoPrazo == "vencido" {
			cor = "#b03a2e"
		} else if p.SituacaoPrazo == "urgente" || p.SituacaoPrazo == "vence_hoje" {
			cor = "#d98a00"
		}
		dias := p.DiasRestantes
		if dias < -30 {
			dias = -30
		}
		if dias > 45 {
			dias = 45
		}
		x2 := 430 + dias*6
		x, w := 430, x2-430
		if w < 0 {
			x, w = x2, -w
		}
		if w == 0 {
			w = 3
		}
		fmt.Fprintf(&b, `<text x="40" y="%d" font-family="monospace" font-size="14" fill="#123528">%s %s</text>`+"\n", y+5, p.Senha, p.Numero)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="18" rx="3" fill="%s"/>`+"\n", x, y-8, w, cor)
		fmt.Fprintf(&b, `<text x="716" y="%d" font-family="monospace" font-size="13" fill="%s">%+d d · %s</text>`+"\n", y+5, cor, p.DiasRestantes, p.SituacaoPrazo)
		y += 52
	}
	fmt.Fprintf(&b, `<text x="40" y="%d" font-family="monospace" font-size="14" fill="#123528">Documentos pendentes: %d · benefícios ativos: %d</text>`+"\n", y+16, r.DocumentosPendentes, r.BeneficiosAtivos)
	b.WriteString(`<text x="40" y="416" font-family="monospace" font-size="12" fill="#8a7a5c">Organização apenas: não garante benefício nem substitui o órgão oficial. Gráfico gerado pelo próprio ARA 565.</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
