// ARA 565 — Serviços Públicos: protocolos, benefícios e burocracia do cidadão.
// Organização local apenas: não garante benefício nem substitui o órgão oficial.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const Ressalva = "Organização pessoal apenas: não garante benefício, não protocola nada e não substitui o órgão oficial. Confira prazos e exigências sempre no canal oficial do órgão."

const DataDemo = "2026-12-15"

type Documento struct {
	Nome     string `json:"nome"`
	Entregue bool   `json:"entregue"`
}

type Protocolo struct {
	Numero     string      `json:"numero"`
	Orgao      string      `json:"orgao"`
	Servico    string      `json:"servico"`
	Abertura   string      `json:"abertura"`
	Prazo      string      `json:"prazo"`
	Status     string      `json:"status"` // aberto, aguardando_documento, em_analise, concluido, indeferido
	Documentos []Documento `json:"documentos"`
}

type Beneficio struct {
	Nome           string  `json:"nome"`
	Orgao          string  `json:"orgao"`
	Situacao       string  `json:"situacao"` // ativo, em_analise, suspenso, encerrado
	ProximaRevisao string  `json:"proximaRevisao,omitempty"`
	ValorMensal    float64 `json:"valorMensal,omitempty"`
}

type Carteira struct {
	Cidadao    string      `json:"cidadao"`
	Protocolos []Protocolo `json:"protocolos"`
	Beneficios []Beneficio `json:"beneficios"`
}

type ProtocoloResumo struct {
	Numero              string   `json:"numero"`
	Orgao               string   `json:"orgao"`
	Servico             string   `json:"servico"`
	Status              string   `json:"status"`
	Prazo               string   `json:"prazo"`
	DiasRestantes       int      `json:"diasRestantes"`
	SituacaoPrazo       string   `json:"situacaoPrazo"` // vencido, vence_hoje, urgente, no_prazo, encerrado
	DocumentosTotal     int      `json:"documentosTotal"`
	DocumentosEntregues int      `json:"documentosEntregues"`
	Pendentes           []string `json:"pendentes"`
	Completude          float64  `json:"completudePercentual"`
	Senha               string   `json:"senha"`
}

type BeneficioResumo struct {
	Nome            string  `json:"nome"`
	Orgao           string  `json:"orgao"`
	Situacao        string  `json:"situacao"`
	ProximaRevisao  string  `json:"proximaRevisao,omitempty"`
	DiasParaRevisao *int    `json:"diasParaRevisao,omitempty"`
	Alerta          string  `json:"alerta"` // revisao_vencida, revisao_proxima, ok, sem_data, encerrado
	ValorMensal     float64 `json:"valorMensal,omitempty"`
}

type Resumo struct {
	Cidadao             string            `json:"cidadao"`
	Referencia          string            `json:"referencia"`
	Protocolos          []ProtocoloResumo `json:"protocolos"`
	Fila                []string          `json:"filaSenhas"` // senhas na ordem de atendimento sugerida
	Beneficios          []BeneficioResumo `json:"beneficios"`
	TotalProtocolos     int               `json:"totalProtocolos"`
	Abertos             int               `json:"abertos"`
	Vencidos            int               `json:"vencidos"`
	Urgentes            int               `json:"urgentes"`
	DocumentosPendentes int               `json:"documentosPendentes"`
	BeneficiosAtivos    int               `json:"beneficiosAtivos"`
	ValorMensalAtivo    float64           `json:"valorMensalAtivo"`
	ProximoPrazo        string            `json:"proximoPrazo,omitempty"`
	Ressalva            string            `json:"ressalva"`
}

func parseData(s string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(s))
	if err != nil {
		return time.Time{}, fmt.Errorf("data inválida %q (use AAAA-MM-DD)", s)
	}
	return t, nil
}

func diasEntre(de, ate time.Time) int {
	return int(math.Round(ate.Sub(de).Hours() / 24))
}

func encerrado(status string) bool {
	s := strings.ToLower(strings.TrimSpace(status))
	return s == "concluido" || s == "concluído" || s == "indeferido" || s == "encerrado" || s == "cancelado"
}

// SituacaoPrazo classifica o prazo de um protocolo aberto.
func SituacaoPrazo(dias int, status string) string {
	if encerrado(status) {
		return "encerrado"
	}
	switch {
	case dias < 0:
		return "vencido"
	case dias == 0:
		return "vence_hoje"
	case dias <= 7:
		return "urgente"
	default:
		return "no_prazo"
	}
}

// Senha gera a senha de atendimento determinística a partir da posição na fila.
func Senha(posicao int) string {
	return fmt.Sprintf("%c-%03d", 'A'+rune(posicao/100%26), posicao%100+1)
}

func LerCarteira(dados []byte) (Carteira, error) {
	var c Carteira
	if err := json.Unmarshal(dados, &c); err != nil {
		return Carteira{}, fmt.Errorf("JSON inválido: %w", err)
	}
	return c, nil
}

func Analisar(c Carteira, referencia string) (Resumo, error) {
	ref, err := parseData(referencia)
	if err != nil {
		return Resumo{}, err
	}
	r := Resumo{Cidadao: c.Cidadao, Referencia: referencia, Ressalva: Ressalva,
		Protocolos: []ProtocoloResumo{}, Beneficios: []BeneficioResumo{}, Fila: []string{}}
	if r.Cidadao == "" {
		r.Cidadao = "Cidadão de exemplo"
	}
	for _, p := range c.Protocolos {
		if strings.TrimSpace(p.Numero) == "" {
			return Resumo{}, fmt.Errorf("protocolo sem número")
		}
		prazo, err := parseData(p.Prazo)
		if err != nil {
			return Resumo{}, fmt.Errorf("protocolo %s: %w", p.Numero, err)
		}
		if p.Abertura != "" {
			ab, err := parseData(p.Abertura)
			if err != nil {
				return Resumo{}, fmt.Errorf("protocolo %s: %w", p.Numero, err)
			}
			if prazo.Before(ab) {
				return Resumo{}, fmt.Errorf("protocolo %s: prazo anterior à abertura", p.Numero)
			}
		}
		pendentes := []string{}
		entregues := 0
		for _, d := range p.Documentos {
			if d.Entregue {
				entregues++
			} else {
				pendentes = append(pendentes, d.Nome)
			}
		}
		completude := 100.0
		if len(p.Documentos) > 0 {
			completude = math.Round(float64(entregues)/float64(len(p.Documentos))*1000) / 10
		}
		dias := diasEntre(ref, prazo)
		pr := ProtocoloResumo{
			Numero: p.Numero, Orgao: p.Orgao, Servico: p.Servico, Status: p.Status,
			Prazo: p.Prazo, DiasRestantes: dias, SituacaoPrazo: SituacaoPrazo(dias, p.Status),
			DocumentosTotal: len(p.Documentos), DocumentosEntregues: entregues,
			Pendentes: pendentes, Completude: completude,
		}
		r.Protocolos = append(r.Protocolos, pr)
		r.TotalProtocolos++
		if !encerrado(p.Status) {
			r.Abertos++
			r.DocumentosPendentes += len(pendentes)
			switch pr.SituacaoPrazo {
			case "vencido":
				r.Vencidos++
			case "vence_hoje", "urgente":
				r.Urgentes++
			}
			if r.ProximoPrazo == "" || p.Prazo < r.ProximoPrazo {
				r.ProximoPrazo = p.Prazo
			}
		}
	}
	// Fila de atendimento: abertos primeiro, vencidos na frente, depois menor
	// prazo, desempate por mais documentos pendentes e número.
	ordem := make([]int, len(r.Protocolos))
	for i := range ordem {
		ordem[i] = i
	}
	sort.SliceStable(ordem, func(a, b int) bool {
		pa, pb := r.Protocolos[ordem[a]], r.Protocolos[ordem[b]]
		ea, eb := encerrado(pa.Status), encerrado(pb.Status)
		if ea != eb {
			return !ea
		}
		if pa.DiasRestantes != pb.DiasRestantes {
			return pa.DiasRestantes < pb.DiasRestantes
		}
		if len(pa.Pendentes) != len(pb.Pendentes) {
			return len(pa.Pendentes) > len(pb.Pendentes)
		}
		return pa.Numero < pb.Numero
	})
	for pos, idx := range ordem {
		r.Protocolos[idx].Senha = Senha(pos)
		if !encerrado(r.Protocolos[idx].Status) {
			r.Fila = append(r.Fila, r.Protocolos[idx].Senha+" · "+r.Protocolos[idx].Numero)
		}
	}
	for _, b := range c.Beneficios {
		br := BeneficioResumo{Nome: b.Nome, Orgao: b.Orgao, Situacao: b.Situacao,
			ProximaRevisao: b.ProximaRevisao, ValorMensal: b.ValorMensal, Alerta: "sem_data"}
		if strings.ToLower(b.Situacao) == "encerrado" {
			br.Alerta = "encerrado"
		} else if b.ProximaRevisao != "" {
			rev, err := parseData(b.ProximaRevisao)
			if err != nil {
				return Resumo{}, fmt.Errorf("benefício %s: %w", b.Nome, err)
			}
			d := diasEntre(ref, rev)
			br.DiasParaRevisao = &d
			switch {
			case d < 0:
				br.Alerta = "revisao_vencida"
			case d <= 30:
				br.Alerta = "revisao_proxima"
			default:
				br.Alerta = "ok"
			}
		}
		if strings.ToLower(b.Situacao) == "ativo" {
			r.BeneficiosAtivos++
			r.ValorMensalAtivo += b.ValorMensal
		}
		r.Beneficios = append(r.Beneficios, br)
	}
	r.ValorMensalAtivo = math.Round(r.ValorMensalAtivo*100) / 100
	return r, nil
}
