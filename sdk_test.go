package main

import (
	"os"
	"strings"
	"testing"
)

func TestValidarExemploAprovado(t *testing.T) {
	v := Validar(SpecExemplo())
	if !v.Valida || len(v.Erros) != 0 || len(v.Avisos) != 0 {
		t.Fatalf("exemplo deveria aprovar sem avisos: %+v", v)
	}
}

func TestValidarErros(t *testing.T) {
	s := Spec{Nome: "", Operacoes: []Operacao{
		{Nome: "9quebrado", Metodo: "FETCH", Caminho: "sem-barra/{id}",
			Parametros: []Parametro{{"x", "magico", true, "bolso"}}},
		{Nome: "9quebrado", Metodo: "GET", Caminho: "/ok"},
	}}
	v := Validar(s)
	if v.Valida {
		t.Fatal("spec quebrada não pode ser válida")
	}
	junto := strings.Join(v.Erros, " | ")
	for _, trecho := range []string{"nome da API vazio", "identificador válido", "duplicada", "não suportado", "começar com /", "tipo", "local", "não foi declarado"} {
		if !strings.Contains(junto, trecho) {
			t.Errorf("faltou erro contendo %q em: %s", trecho, junto)
		}
	}
}

func TestValidarParamPathForaDoCaminho(t *testing.T) {
	s := Spec{Nome: "X", Versao: "1", Operacoes: []Operacao{
		{Nome: "pegar", Metodo: "GET", Caminho: "/coisas", Descricao: "d",
			Parametros: []Parametro{{"id", "inteiro", true, "path"}}},
	}}
	if v := Validar(s); v.Valida || !strings.Contains(strings.Join(v.Erros, " "), "não aparece no caminho") {
		t.Fatalf("esperava erro de path: %+v", v)
	}
}

func TestGerarTresLinguagens(t *testing.T) {
	s := SpecExemplo()
	goCod := GerarGo(s)
	for _, trecho := range []string{"package cliente", "func (c *Cliente) ListarLivros(busca string, limite int)",
		`func (c *Cliente) ObterLivro(id int)`, `fmt.Sprintf("/livros/%v", id)`, "url.Values{}", "json.Marshal"} {
		if !strings.Contains(goCod, trecho) {
			t.Errorf("Go sem %q", trecho)
		}
	}
	ts := GerarTS(s)
	for _, trecho := range []string{"export class Cliente", "async listarLivros(busca?: string, limite?: number)",
		"let caminho = `/livros/${id}`;", "method: \"DELETE\"", "JSON.stringify({ titulo, autor, preco })"} {
		if !strings.Contains(ts, trecho) {
			t.Errorf("TS sem %q", trecho)
		}
	}
	py := GerarPy(s)
	for _, trecho := range []string{"class Cliente:", "def listar_livros(self, busca: str | None = None, limite: int | None = None):",
		"def obter_livro(self, id: int):", `caminho = f"/livros/{id}"`, "urllib.request.urlopen"} {
		if !strings.Contains(py, trecho) {
			t.Errorf("Py sem %q", trecho)
		}
	}
	// determinístico: gerar duas vezes dá o mesmo byte a byte
	if GerarGo(s) != goCod || GerarTS(s) != ts || GerarPy(s) != py {
		t.Fatal("geração não determinística")
	}
	if _, err := Gerar(s, "rust"); err == nil {
		t.Fatal("linguagem desconhecida deveria dar erro")
	}
}

func TestGerarGoSemQueryNemBodyNaoImportaSobra(t *testing.T) {
	s := Spec{Nome: "Eco", Versao: "1", Operacoes: []Operacao{
		{Nome: "ping", Metodo: "GET", Caminho: "/ping", Descricao: "d"},
	}}
	cod := GerarGo(s)
	for _, sobra := range []string{"net/url", "encoding/json", "\"bytes\"", "\"fmt\""} {
		if strings.Contains(cod, sobra) {
			t.Errorf("import desnecessário %s em:\n%s", sobra, cod)
		}
	}
}

func TestMetricas(t *testing.T) {
	m := SpecExemplo().Metricas()
	if m.Operacoes != 5 || m.PorMetodo["GET"] != 2 || m.PorMetodo["DELETE"] != 1 ||
		m.Parametros != 9 || m.Obrigatorios != 6 || m.CoberturaDescricao != 100 {
		t.Fatalf("métricas inesperadas: %+v", m)
	}
	if m.LinhasGo <= 0 || m.LinhasTS <= 0 || m.LinhasPy <= 0 {
		t.Fatalf("linhas deveriam ser positivas: %+v", m)
	}
}

func TestDiffExemplo(t *testing.T) {
	d := CompararSpecs(SpecExemplo(), SpecExemploV2())
	if d.Adicionadas != 1 || d.Removidas != 1 || d.Alteradas != 2 || d.Breaking != 2 {
		t.Fatalf("diff inesperado: %+v", d)
	}
	if !strings.HasPrefix(d.SugestaoSemver, "major") {
		t.Fatalf("semver deveria ser major: %s", d.SugestaoSemver)
	}
	texto := d.ResumoTexto()
	for _, trecho := range []string{"+ emprestarLivro", "− atualizarEstoque", "[BREAKING]", "filial", "isbn"} {
		if !strings.Contains(texto, trecho) {
			t.Errorf("resumo sem %q:\n%s", trecho, texto)
		}
	}
}

func TestDiffSemBreakingSugereMinorEPatch(t *testing.T) {
	a := SpecExemplo()
	b := SpecExemplo()
	b.Operacoes = append(b.Operacoes, Operacao{Nome: "novo", Metodo: "GET", Caminho: "/novo"})
	if d := CompararSpecs(a, b); d.Breaking != 0 || !strings.HasPrefix(d.SugestaoSemver, "minor") {
		t.Fatalf("só adição deveria ser minor: %+v", d)
	}
	if d := CompararSpecs(a, a); len(d.Mudancas) != 0 || !strings.HasPrefix(d.SugestaoSemver, "patch") {
		t.Fatalf("spec igual deveria ser patch sem mudanças: %+v", d)
	}
}

func TestDiffTipoEMetodoSaoBreaking(t *testing.T) {
	a := SpecExemplo()
	b := SpecExemplo()
	b.Operacoes[1].Metodo = "POST"
	b.Operacoes[1].Parametros[0].Tipo = "texto"
	d := CompararSpecs(a, b)
	if d.Breaking != 1 || d.Alteradas != 1 {
		t.Fatalf("esperava 1 alterada breaking: %+v", d)
	}
}

func TestDemoDeterministica(t *testing.T) {
	if Demo().ResumoTexto() != Demo().ResumoTexto() {
		t.Fatal("demo não determinística")
	}
	texto := Demo().ResumoTexto()
	for _, trecho := range []string{"Livraria 1.0.0", "molde aprovado", "Cópias cortadas", "breaking: 2"} {
		if !strings.Contains(texto, trecho) {
			t.Errorf("demo sem %q", trecho)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := GraficoSVG()
	if g != GraficoSVG() || !strings.HasPrefix(g, "<svg") || !strings.Contains(g, "TypeScript") {
		t.Fatal("gráfico inválido ou não determinístico")
	}
}

func TestExemplosDoDiscoBatemComDemo(t *testing.T) {
	for arquivo, esperado := range map[string]Spec{
		"exemplo/api.json":    SpecExemplo(),
		"exemplo/api-v2.json": SpecExemploV2(),
	} {
		dados, err := os.ReadFile(arquivo)
		if err != nil {
			t.Fatal(err)
		}
		s, err := ParseSpec(dados)
		if err != nil {
			t.Fatal(err)
		}
		if !Validar(s).Valida {
			t.Fatalf("%s deveria ser válida: %+v", arquivo, Validar(s))
		}
		if GerarGo(s) != GerarGo(esperado) || len(s.Operacoes) != len(esperado.Operacoes) {
			t.Fatalf("%s diverge da spec embutida", arquivo)
		}
	}
}

func TestParseSpecRejeitaLixo(t *testing.T) {
	if _, err := ParseSpec([]byte("{não é json")); err == nil {
		t.Fatal("JSON quebrado deveria dar erro")
	}
	if _, err := ParseSpec([]byte(`{"nome":"X","campoInventado":1}`)); err == nil {
		t.Fatal("campo desconhecido deveria dar erro")
	}
}

func TestConversoesDeNome(t *testing.T) {
	if Pascal("listarLivros") != "ListarLivros" || Snake("listarLivros") != "listar_livros" ||
		Snake("obterPorID") != "obter_por_i_d" || Pascal("criar_livro") != "CriarLivro" {
		t.Fatal("conversões de nome erradas")
	}
}
