package main

import (
	"fmt"
	"sort"
	"strings"
)

// Specs de exemplo fixas (mesmas de exemplo/api.json e exemplo/api-v2.json):
// a demo é determinística e offline.
func SpecExemplo() Spec {
	return Spec{
		Nome: "Livraria", Versao: "1.0.0", BaseURL: "https://api.livraria.exemplo/v1",
		Operacoes: []Operacao{
			{Nome: "listarLivros", Metodo: "GET", Caminho: "/livros", Descricao: "Lista livros do catálogo, com busca e limite.", Resposta: "Livro[]",
				Parametros: []Parametro{{"busca", "texto", false, "query"}, {"limite", "inteiro", false, "query"}}},
			{Nome: "obterLivro", Metodo: "GET", Caminho: "/livros/{id}", Descricao: "Busca um livro pelo id.", Resposta: "Livro",
				Parametros: []Parametro{{"id", "inteiro", true, "path"}}},
			{Nome: "criarLivro", Metodo: "POST", Caminho: "/livros", Descricao: "Cadastra um livro novo.", Resposta: "Livro",
				Parametros: []Parametro{{"titulo", "texto", true, "body"}, {"autor", "texto", true, "body"}, {"preco", "numero", false, "body"}}},
			{Nome: "atualizarEstoque", Metodo: "PATCH", Caminho: "/livros/{id}/estoque", Descricao: "Ajusta a quantidade em estoque.", Resposta: "Livro",
				Parametros: []Parametro{{"id", "inteiro", true, "path"}, {"quantidade", "inteiro", true, "body"}}},
			{Nome: "removerLivro", Metodo: "DELETE", Caminho: "/livros/{id}", Descricao: "Remove um livro do catálogo.", Resposta: "void",
				Parametros: []Parametro{{"id", "inteiro", true, "path"}}},
		},
	}
}

func SpecExemploV2() Spec {
	s := SpecExemplo()
	s.Versao = "2.0.0"
	// listarLivros ganha parâmetro obrigatório (breaking); criarLivro ganha
	// opcional; atualizarEstoque some (breaking); emprestarLivro entra.
	s.Operacoes[0].Parametros = append(s.Operacoes[0].Parametros, Parametro{"filial", "texto", true, "query"})
	s.Operacoes[2].Parametros = append(s.Operacoes[2].Parametros, Parametro{"isbn", "texto", false, "body"})
	s.Operacoes = append(s.Operacoes[:3], s.Operacoes[4])
	s.Operacoes = append(s.Operacoes, Operacao{
		Nome: "emprestarLivro", Metodo: "POST", Caminho: "/livros/{id}/emprestimo",
		Descricao: "Registra o empréstimo de um livro.", Resposta: "Emprestimo",
		Parametros: []Parametro{{"id", "inteiro", true, "path"}, {"leitor", "texto", true, "body"}},
	})
	return s
}

type RelatorioDemo struct {
	Spec      Spec      `json:"spec"`
	Validacao Validacao `json:"validacao"`
	Metricas  Metricas  `json:"metricas"`
	Diff      Diff      `json:"diff"`
}

func Demo() RelatorioDemo {
	s := SpecExemplo()
	return RelatorioDemo{Spec: s, Validacao: Validar(s), Metricas: s.Metricas(),
		Diff: CompararSpecs(s, SpecExemploV2())}
}

func (r RelatorioDemo) ResumoTexto() string {
	var b strings.Builder
	m := r.Metricas
	fmt.Fprintf(&b, "ARA 792 — SDK Generator · fábrica de chaves (demo, dados fictícios)\n")
	fmt.Fprintf(&b, "Molde: %s %s · %s\n", r.Spec.Nome, r.Spec.Versao, r.Spec.BaseURL)
	if r.Validacao.Valida {
		fmt.Fprintf(&b, "Validação: molde aprovado, %d erro(s), %d aviso(s)\n", len(r.Validacao.Erros), len(r.Validacao.Avisos))
	} else {
		fmt.Fprintf(&b, "Validação: %d erro(s): %s\n", len(r.Validacao.Erros), strings.Join(r.Validacao.Erros, "; "))
	}
	var metodos []string
	for k := range m.PorMetodo {
		metodos = append(metodos, k)
	}
	sort.Strings(metodos)
	var partes []string
	for _, k := range metodos {
		partes = append(partes, fmt.Sprintf("%s %d", k, m.PorMetodo[k]))
	}
	fmt.Fprintf(&b, "Operações: %d (%s) · parâmetros: %d (%d obrigatórios) · descrições: %d%%\n",
		m.Operacoes, strings.Join(partes, ", "), m.Parametros, m.Obrigatorios, m.CoberturaDescricao)
	fmt.Fprintf(&b, "Cópias cortadas do molde: Go %d linhas · TypeScript %d linhas · Python %d linhas\n",
		m.LinhasGo, m.LinhasTS, m.LinhasPy)
	for _, op := range r.Spec.Operacoes {
		fmt.Fprintf(&b, "  🔑 %-18s %s %s → Go %s() · TS %s() · Py %s()\n",
			op.Nome, op.Metodo, op.Caminho, Pascal(op.Nome), op.Nome, Snake(op.Nome))
	}
	b.WriteString("\nComparando o molde v1 com o v2 (exemplo/api-v2.json):\n")
	b.WriteString(r.Diff.ResumoTexto())
	b.WriteString("\nGere as suas: ara792 gerar exemplo/api.json todos\n")
	return b.String()
}
