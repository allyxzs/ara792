package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const versao = "1.0.0"
const porta = 7920

func uso() {
	fmt.Print(`ARA 792 — SDK Generator (fábrica de chaves)
Um molde (spec JSON da sua API), três cópias: clientes stub em Go, TypeScript e Python.
Tudo local: nada sai da máquina.

Uso:
  ara792 demo                              molde de exemplo, cópias e diff v1→v2
  ara792 gerar <spec.json> [go|ts|py|todos]  corta o(s) cliente(s) stub (padrão: todos)
  ara792 diff <antes.json> <depois.json>   o que muda entre moldes (e o que quebra)
  ara792 grafico [arquivo]                 gera assets/grafico.svg (ou stdout)
  ara792 serve                             fábrica web em http://127.0.0.1:7920
  ara792 --version | --help
`)
}

func lerSpec(caminho string) Spec {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro ao ler spec:", err)
		os.Exit(1)
	}
	s, err := ParseSpec(dados)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if v := Validar(s); !v.Valida {
		fmt.Fprintln(os.Stderr, "molde reprovado na validação:")
		for _, e := range v.Erros {
			fmt.Fprintln(os.Stderr, "  -", e)
		}
		os.Exit(2)
	} else {
		for _, a := range v.Avisos {
			fmt.Fprintln(os.Stderr, "aviso:", a)
		}
	}
	return s
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Println("ara792", versao)
	case "--help", "-h", "ajuda":
		uso()
	case "demo":
		fmt.Print(Demo().ResumoTexto())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "gerar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara792 gerar <spec.json> [go|ts|py|todos]")
			os.Exit(1)
		}
		ling := "todos"
		if len(args) > 2 {
			ling = strings.ToLower(args[2])
		}
		s := lerSpec(args[1])
		if ling == "todos" {
			for _, l := range []string{"go", "ts", "py"} {
				codigo, _ := Gerar(s, l)
				nome := map[string]string{"go": "cliente.go", "ts": "cliente.ts", "py": "cliente.py"}[l]
				fmt.Printf("// ===== %s (%s) =====\n%s\n", nome, l, codigo)
			}
			return
		}
		codigo, err := Gerar(s, ling)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Print(codigo)
	case "diff":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "uso: ara792 diff <antes.json> <depois.json>")
			os.Exit(1)
		}
		antes := lerSpec(args[1])
		depois := lerSpec(args[2])
		// --json opcional no fim
		if len(args) > 3 && args[3] == "--json" {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(CompararSpecs(antes, depois))
			return
		}
		fmt.Print(CompararSpecs(antes, depois).ResumoTexto())
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		uso()
		os.Exit(1)
	}
}
