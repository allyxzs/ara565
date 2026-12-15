// ARA 565 — Serviços Públicos: protocolos, benefícios e burocracia do cidadão.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const Versao = "1.0.0"

func uso() {
	fmt.Print(`ARA 565 — Serviços Públicos (local e privado)
Uso:
  ara565 demo                     demonstração determinística offline
  ara565 analisar arquivo.json [AAAA-MM-DD]
                                  resume protocolos/benefícios (exemplo/carteira.json)
  ara565 grafico [arquivo.svg]    gera o gráfico SVG (padrão: stdout)
  ara565 serve                    interface web em http://127.0.0.1:5650
  ara565 --version | --help
Ressalva: organização apenas — não garante benefício nem substitui o órgão oficial.
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara565", Versao)
	case "--help", "-h", "help":
		uso()
	case "demo":
		fmt.Print(RodarDemo())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				falhar(err)
			}
			fmt.Println("gráfico escrito em", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "analisar":
		if len(args) < 2 {
			falhar(fmt.Errorf("uso: ara565 analisar arquivo.json [AAAA-MM-DD]"))
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		c, err := LerCarteira(dados)
		if err != nil {
			falhar(err)
		}
		ref := DataDemo
		if len(args) > 2 {
			ref = args[2]
		}
		resumo, err := Analisar(c, ref)
		if err != nil {
			falhar(err)
		}
		saida, _ := json.MarshalIndent(resumo, "", "  ")
		fmt.Println(string(saida))
	case "serve":
		endereco := fmt.Sprintf("127.0.0.1:%d", Porta)
		fmt.Println("ARA 565 em http://" + endereco + " (só localhost; Ctrl+C para parar)")
		if err := http.ListenAndServe(endereco, NovoServidor()); err != nil {
			falhar(err)
		}
	default:
		uso()
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
