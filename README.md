# ARA 565 — Serviços Públicos

![Demonstração do ARA 565](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 565">

**Senha A-001, guichê 03: seus protocolos, documentos e benefícios organizados numa fila por urgência — na sua máquina, sem enfrentar fila de verdade.**

> ⚠️ **Ressalva honesta:** o ARA 565 é uma ferramenta de **organização pessoal**. Ele **não garante benefício, não protocola nada e não substitui o órgão oficial** (Prefeitura, INSS, Detran ou qualquer outro). Ele só organiza o que você informa — números de protocolo, prazos, documentos e benefícios — e faz as contas de dias. Prazos, exigências e decisões são sempre os do canal oficial do órgão; confira lá antes de agir.

Família ARA 5xx (Agentes de Domínio). Local e privado: roda em `127.0.0.1:5650`, só com a biblioteca padrão do Go, sem dependências, sem CDN e sem mandar dado algum para fora da máquina. Não há integração com gov.br, INSS ou prefeitura — os dados são os que você digita ou coloca no arquivo JSON.

## O que faz

- **Protocolos com prazo** — cada protocolo (número, órgão, serviço, abertura, prazo, status) ganha dias restantes a partir de uma data de referência e a classificação `vencido`, `vence_hoje`, `urgente` (≤ 7 dias), `no_prazo` ou `encerrado` (concluído/indeferido).
- **Documentos pendentes** — lista de documentos com entregue/não entregue vira pendências nomeadas e completude percentual por protocolo e no total.
- **Benefícios acompanhados** — situação (ativo, em análise, suspenso, encerrado), valor mensal informado somado só dos ativos e alerta de revisão (`revisao_vencida`, `revisao_proxima` em até 30 dias, `ok`, `sem_data`).
- **Fila de senhas** — os protocolos abertos recebem senhas (`A-001`, `A-002`, …) na ordem sugerida de atendimento: vencidos primeiro, depois o prazo mais próximo, desempate por mais documentos pendentes.
- **Interface web** em forma de guichê de atendimento: painel LED de senha, dispensador vermelho com senha de papel serrilhada, quadro da fila, janela do guichê 03 para conferir um prazo pela API local e botão “Chamar próxima senha”.
- **Gráfico SVG** gerado pelo próprio código (comando `grafico`), determinístico byte a byte: barras de dias restantes de cada protocolo aberto.

## Exemplo conferido (demo)

`./bin/ara565 demo` usa dados fictícios fixos (referência 2026-12-15) e imprime:

```text
ARA 565 — Serviços Públicos · demo (dados fictícios, referência 2026-12-15)
Cidadã: Cidadã de exemplo

Painel de senhas (ordem sugerida de atendimento):
  A-001  2026.004512    Alvará de reforma            prazo 2026-12-12 (-3 dias, vencido) · documentos 2/4
         pendentes: [Planta assinada ART do responsável]
  A-002  INSS-8841      Revisão de benefício         prazo 2026-12-19 (+4 dias, urgente) · documentos 3/3
  A-003  DET-2210       Renovação da CNH             prazo 2027-01-10 (+26 dias, no_prazo) · documentos 1/2
         pendentes: [Exame médico]

Protocolos abertos: 3 · vencidos: 1 · urgentes (≤7 dias): 1 · documentos pendentes: 3
Próximo prazo: 2026-12-12
Benefícios ativos: 2 (R$ 685.50/mês informados)
```

![Guichê do ARA 565](assets/print.png)

![Gráfico gerado pelo próprio ARA 565](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão).

```bash
./bin/ara565 demo                            # demonstração determinística offline
./bin/ara565 analisar exemplo/carteira.json  # resume sua carteira JSON
./bin/ara565 analisar minha.json 2026-12-15  # com data de referência
./bin/ara565 grafico assets/grafico.svg      # regenera o gráfico
./bin/ara565 serve                           # http://127.0.0.1:5650
./bin/ara565 --version
```

O formato do arquivo está em [`exemplo/carteira.json`](exemplo/carteira.json): `cidadao`, `protocolos[]` (`numero`, `orgao`, `servico`, `abertura`, `prazo`, `status`, `documentos[]` com `nome`/`entregue`) e `beneficios[]` (`nome`, `orgao`, `situacao`, `proximaRevisao`, `valorMensal`). Datas em `AAAA-MM-DD`; prazo anterior à abertura e protocolo sem número são rejeitados com erro claro.

## Interface web e API JSON

`./bin/ara565 serve` sobe só em localhost (`127.0.0.1:5650`):

| Rota | O que devolve |
|---|---|
| `GET /` | guichê com painel de senha, dispensador e quadro da fila |
| `GET /api/health` | `{"ok":true,"agente":"ara565","porta":5650}` |
| `GET /api/demo` | resumo JSON da demo (protocolos, fila, benefícios) |
| `POST /api/analisar` | `{"carteira": {...}, "referencia": "2026-12-15"}` → resumo |

## Testes

```bash
make test    # go vet + go test ./... -count=1
make check   # testes + gráfico com diff byte a byte + demo + analisar no exemplo
make assets  # regenera print.png e demo.gif (Python + PIL)
```

São 10 testes cobrindo classificação de prazos, resumo da demo (fila, pendências, benefícios, ressalva), validações de entrada, demo e gráfico determinísticos e o servidor (`/api/health`, `/api/demo`, `POST /api/analisar`, página e 404). O CI (`.github/workflows/ci.yml`, ubuntu-24.04) roda testes, demo, gráfico com diff e o comando `analisar` no exemplo.

## Privacidade

Tudo local: nenhum número de protocolo ou dado de benefício sai da máquina, não há conta, telemetria nem rede externa. O servidor escuta apenas em `127.0.0.1`. Seus arquivos JSON ficam onde você os guardar — proteja-os como protegeria a pastinha de documentos que você leva ao guichê.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
