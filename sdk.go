package main

import (
	"encoding/json"
	"fmt"
	"go/format"
	"regexp"
	"sort"
	"strings"
)

// Spec é a descrição JSON de uma API: o "molde" do qual a fábrica corta
// cópias (clientes stub) em Go, TypeScript e Python.
type Spec struct {
	Nome      string     `json:"nome"`
	Versao    string     `json:"versao"`
	BaseURL   string     `json:"baseUrl"`
	Operacoes []Operacao `json:"operacoes"`
}

type Operacao struct {
	Nome       string      `json:"nome"`
	Metodo     string      `json:"metodo"`
	Caminho    string      `json:"caminho"`
	Descricao  string      `json:"descricao,omitempty"`
	Parametros []Parametro `json:"parametros,omitempty"`
	Resposta   string      `json:"resposta,omitempty"`
}

type Parametro struct {
	Nome        string `json:"nome"`
	Tipo        string `json:"tipo"` // texto | inteiro | numero | booleano
	Obrigatorio bool   `json:"obrigatorio"`
	Local       string `json:"local"` // query | path | header | body
}

type Validacao struct {
	Valida bool     `json:"valida"`
	Erros  []string `json:"erros"`
	Avisos []string `json:"avisos"`
}

type Metricas struct {
	Operacoes          int            `json:"operacoes"`
	PorMetodo          map[string]int `json:"porMetodo"`
	Parametros         int            `json:"parametros"`
	Obrigatorios       int            `json:"obrigatorios"`
	CoberturaDescricao int            `json:"coberturaDescricaoPct"`
	LinhasGo           int            `json:"linhasGo"`
	LinhasTS           int            `json:"linhasTs"`
	LinhasPy           int            `json:"linhasPy"`
}

var (
	reIdent   = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
	reParam   = regexp.MustCompile(`\{([a-zA-Z_][a-zA-Z0-9_]*)\}`)
	metodosOK = map[string]bool{"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true}
	tiposOK   = map[string]bool{"texto": true, "inteiro": true, "numero": true, "booleano": true}
	locaisOK  = map[string]bool{"query": true, "path": true, "header": true, "body": true}
)

func ParseSpec(dados []byte) (Spec, error) {
	var s Spec
	dec := json.NewDecoder(strings.NewReader(string(dados)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return Spec{}, fmt.Errorf("spec JSON inválida: %w", err)
	}
	return s, nil
}

// Validar confere o molde antes de cortar qualquer cópia.
func Validar(s Spec) Validacao {
	v := Validacao{Erros: []string{}, Avisos: []string{}}
	if strings.TrimSpace(s.Nome) == "" {
		v.Erros = append(v.Erros, "nome da API vazio")
	}
	if strings.TrimSpace(s.Versao) == "" {
		v.Avisos = append(v.Avisos, "versão não informada; as cópias saem sem carimbo de versão")
	}
	if len(s.Operacoes) == 0 {
		v.Erros = append(v.Erros, "nenhuma operação na spec")
	}
	vistos := map[string]bool{}
	for _, op := range s.Operacoes {
		rotulo := op.Nome
		if rotulo == "" {
			rotulo = "(sem nome)"
		}
		if !reIdent.MatchString(op.Nome) {
			v.Erros = append(v.Erros, fmt.Sprintf("operação %q: nome não é identificador válido", rotulo))
		}
		if vistos[op.Nome] {
			v.Erros = append(v.Erros, fmt.Sprintf("operação %q duplicada", rotulo))
		}
		vistos[op.Nome] = true
		if !metodosOK[strings.ToUpper(op.Metodo)] {
			v.Erros = append(v.Erros, fmt.Sprintf("operação %s: método %q não suportado (GET/POST/PUT/PATCH/DELETE)", rotulo, op.Metodo))
		}
		if !strings.HasPrefix(op.Caminho, "/") {
			v.Erros = append(v.Erros, fmt.Sprintf("operação %s: caminho %q deve começar com /", rotulo, op.Caminho))
		}
		if strings.TrimSpace(op.Descricao) == "" {
			v.Avisos = append(v.Avisos, fmt.Sprintf("operação %s sem descrição", rotulo))
		}
		noCaminho := map[string]bool{}
		for _, m := range reParam.FindAllStringSubmatch(op.Caminho, -1) {
			noCaminho[m[1]] = true
		}
		declarados := map[string]bool{}
		for _, p := range op.Parametros {
			if !reIdent.MatchString(p.Nome) {
				v.Erros = append(v.Erros, fmt.Sprintf("operação %s: parâmetro %q não é identificador válido", rotulo, p.Nome))
			}
			if declarados[p.Nome] {
				v.Erros = append(v.Erros, fmt.Sprintf("operação %s: parâmetro %q duplicado", rotulo, p.Nome))
			}
			declarados[p.Nome] = true
			if !tiposOK[p.Tipo] {
				v.Erros = append(v.Erros, fmt.Sprintf("operação %s: parâmetro %s com tipo %q desconhecido (texto/inteiro/numero/booleano)", rotulo, p.Nome, p.Tipo))
			}
			if !locaisOK[p.Local] {
				v.Erros = append(v.Erros, fmt.Sprintf("operação %s: parâmetro %s com local %q desconhecido (query/path/header/body)", rotulo, p.Nome, p.Local))
			}
			if p.Local == "path" && !noCaminho[p.Nome] {
				v.Erros = append(v.Erros, fmt.Sprintf("operação %s: parâmetro de path %s não aparece no caminho %s", rotulo, p.Nome, op.Caminho))
			}
			if p.Local == "path" && !p.Obrigatorio {
				v.Avisos = append(v.Avisos, fmt.Sprintf("operação %s: parâmetro de path %s deveria ser obrigatório", rotulo, p.Nome))
			}
		}
		for nome := range noCaminho {
			if !declarados[nome] {
				v.Erros = append(v.Erros, fmt.Sprintf("operação %s: {%s} está no caminho mas não foi declarado", rotulo, nome))
			}
		}
	}
	sort.Strings(v.Erros)
	sort.Strings(v.Avisos)
	v.Valida = len(v.Erros) == 0
	return v
}

func (s Spec) Metricas() Metricas {
	m := Metricas{PorMetodo: map[string]int{}}
	descritas := 0
	for _, op := range s.Operacoes {
		m.Operacoes++
		m.PorMetodo[strings.ToUpper(op.Metodo)]++
		if strings.TrimSpace(op.Descricao) != "" {
			descritas++
		}
		for _, p := range op.Parametros {
			m.Parametros++
			if p.Obrigatorio {
				m.Obrigatorios++
			}
		}
	}
	if m.Operacoes > 0 {
		m.CoberturaDescricao = descritas * 100 / m.Operacoes
	}
	m.LinhasGo = contarLinhas(GerarGo(s))
	m.LinhasTS = contarLinhas(GerarTS(s))
	m.LinhasPy = contarLinhas(GerarPy(s))
	return m
}

func contarLinhas(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(strings.TrimSuffix(s, "\n"), "\n") + 1
}

// ---- conversões de nome ----

func Pascal(nome string) string {
	if nome == "" {
		return nome
	}
	partes := strings.Split(nome, "_")
	for i, p := range partes {
		if p != "" {
			partes[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(partes, "")
}

func Snake(nome string) string {
	var b strings.Builder
	for i, r := range nome {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r - 'A' + 'a')
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func tipoGo(t string) string {
	switch t {
	case "inteiro":
		return "int"
	case "numero":
		return "float64"
	case "booleano":
		return "bool"
	default:
		return "string"
	}
}

func tipoTS(t string) string {
	switch t {
	case "inteiro", "numero":
		return "number"
	case "booleano":
		return "boolean"
	default:
		return "string"
	}
}

func tipoPy(t string) string {
	switch t {
	case "inteiro":
		return "int"
	case "numero":
		return "float"
	case "booleano":
		return "bool"
	default:
		return "str"
	}
}

func cabecalho(s Spec, prefixo string) string {
	return fmt.Sprintf("%s Cliente stub de %s (versão %s) — cópia cortada pelo ARA 792 SDK Generator.\n%s Não edite à mão: ajuste a spec e gere de novo.\n",
		prefixo, s.Nome, ouPadrao(s.Versao, "sem versão"), prefixo)
}

func ouPadrao(v, padrao string) string {
	if strings.TrimSpace(v) == "" {
		return padrao
	}
	return v
}

// caminhoGo troca {id} por %v e devolve os nomes na ordem do caminho.
func parametrosDoCaminho(op Operacao) []string {
	var nomes []string
	for _, m := range reParam.FindAllStringSubmatch(op.Caminho, -1) {
		nomes = append(nomes, m[1])
	}
	return nomes
}

func paramsPorLocal(op Operacao, local string) []Parametro {
	var out []Parametro
	for _, p := range op.Parametros {
		if p.Local == local {
			out = append(out, p)
		}
	}
	return out
}

// GerarGo corta a cópia em Go: struct Cliente + um método por operação.
func GerarGo(s Spec) string {
	var b strings.Builder
	b.WriteString(cabecalho(s, "//"))
	temQuery, temBody, temFmt := false, false, false
	for _, op := range s.Operacoes {
		if len(paramsPorLocal(op, "query")) > 0 {
			temQuery = true
		}
		if len(paramsPorLocal(op, "body")) > 0 {
			temBody = true
		}
		if len(parametrosDoCaminho(op)) > 0 || len(paramsPorLocal(op, "query")) > 0 || len(paramsPorLocal(op, "header")) > 0 {
			temFmt = true
		}
	}
	b.WriteString("package cliente\n\nimport (\n")
	if temBody {
		b.WriteString("\t\"bytes\"\n\t\"encoding/json\"\n")
	}
	if temFmt {
		b.WriteString("\t\"fmt\"\n")
	}
	b.WriteString("\t\"io\"\n\t\"net/http\"\n")
	if temQuery {
		b.WriteString("\t\"net/url\"\n")
	}
	b.WriteString(")\n\n")
	b.WriteString("// Cliente fala com a API " + s.Nome + ".\ntype Cliente struct {\n\tBaseURL string\n\tHTTP    *http.Client\n}\n\n")
	fmt.Fprintf(&b, "func NovoCliente() *Cliente {\n\treturn &Cliente{BaseURL: %q, HTTP: http.DefaultClient}\n}\n", ouPadrao(s.BaseURL, "http://127.0.0.1"))
	for _, op := range s.Operacoes {
		b.WriteString("\n")
		if op.Descricao != "" {
			fmt.Fprintf(&b, "// %s — %s %s. %s\n", Pascal(op.Nome), strings.ToUpper(op.Metodo), op.Caminho, op.Descricao)
		}
		var args []string
		for _, p := range op.Parametros {
			args = append(args, p.Nome+" "+tipoGo(p.Tipo))
		}
		fmt.Fprintf(&b, "func (c *Cliente) %s(%s) ([]byte, error) {\n", Pascal(op.Nome), strings.Join(args, ", "))
		fmtStr := reParam.ReplaceAllString(op.Caminho, "%v")
		if nomes := parametrosDoCaminho(op); len(nomes) > 0 {
			fmt.Fprintf(&b, "\tcaminho := fmt.Sprintf(%q, %s)\n", fmtStr, strings.Join(nomes, ", "))
		} else {
			fmt.Fprintf(&b, "\tcaminho := %q\n", op.Caminho)
		}
		if qs := paramsPorLocal(op, "query"); len(qs) > 0 {
			b.WriteString("\tq := url.Values{}\n")
			for _, p := range qs {
				fmt.Fprintf(&b, "\tq.Set(%q, fmt.Sprint(%s))\n", p.Nome, p.Nome)
			}
			b.WriteString("\tcaminho += \"?\" + q.Encode()\n")
		}
		if bs := paramsPorLocal(op, "body"); len(bs) > 0 {
			b.WriteString("\tcorpo, _ := json.Marshal(map[string]any{\n")
			for _, p := range bs {
				fmt.Fprintf(&b, "\t\t%q: %s,\n", p.Nome, p.Nome)
			}
			b.WriteString("\t})\n")
			fmt.Fprintf(&b, "\treq, err := http.NewRequest(%q, c.BaseURL+caminho, bytes.NewReader(corpo))\n", strings.ToUpper(op.Metodo))
			b.WriteString("\tif err == nil {\n\t\treq.Header.Set(\"Content-Type\", \"application/json\")\n\t}\n")
		} else {
			fmt.Fprintf(&b, "\treq, err := http.NewRequest(%q, c.BaseURL+caminho, nil)\n", strings.ToUpper(op.Metodo))
		}
		for _, p := range paramsPorLocal(op, "header") {
			fmt.Fprintf(&b, "\tif err == nil {\n\t\treq.Header.Set(%q, fmt.Sprint(%s))\n\t}\n", p.Nome, p.Nome)
		}
		b.WriteString("\tif err != nil {\n\t\treturn nil, err\n\t}\n\tresp, err := c.HTTP.Do(req)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\tdefer resp.Body.Close()\n\treturn io.ReadAll(resp.Body)\n}\n")
	}
	if formatado, err := format.Source([]byte(b.String())); err == nil {
		return string(formatado)
	}
	return b.String()
}

// GerarTS corta a cópia em TypeScript: classe com fetch.
func GerarTS(s Spec) string {
	var b strings.Builder
	b.WriteString(cabecalho(s, "//"))
	fmt.Fprintf(&b, "export class Cliente {\n  constructor(private baseUrl = %q) {}\n", ouPadrao(s.BaseURL, "http://127.0.0.1"))
	for _, op := range s.Operacoes {
		b.WriteString("\n")
		if op.Descricao != "" {
			fmt.Fprintf(&b, "  /** %s %s — %s */\n", strings.ToUpper(op.Metodo), op.Caminho, op.Descricao)
		}
		var args []string
		for _, p := range op.Parametros {
			opt := ""
			if !p.Obrigatorio {
				opt = "?"
			}
			args = append(args, p.Nome+opt+": "+tipoTS(p.Tipo))
		}
		fmt.Fprintf(&b, "  async %s(%s): Promise<unknown> {\n", op.Nome, strings.Join(args, ", "))
		caminho := op.Caminho
		for _, nome := range parametrosDoCaminho(op) {
			caminho = strings.ReplaceAll(caminho, "{"+nome+"}", "${"+nome+"}")
		}
		fmt.Fprintf(&b, "    let caminho = `%s`;\n", caminho)
		if qs := paramsPorLocal(op, "query"); len(qs) > 0 {
			b.WriteString("    const q = new URLSearchParams();\n")
			for _, p := range qs {
				fmt.Fprintf(&b, "    if (%s !== undefined) q.set(%q, String(%s));\n", p.Nome, p.Nome, p.Nome)
			}
			b.WriteString("    const qs = q.toString();\n    if (qs) caminho += \"?\" + qs;\n")
		}
		fmt.Fprintf(&b, "    const resp = await fetch(this.baseUrl + caminho, { method: %q", strings.ToUpper(op.Metodo))
		if bs := paramsPorLocal(op, "body"); len(bs) > 0 {
			var campos []string
			for _, p := range bs {
				campos = append(campos, p.Nome)
			}
			fmt.Fprintf(&b, ", headers: { \"Content-Type\": \"application/json\" }, body: JSON.stringify({ %s })", strings.Join(campos, ", "))
		}
		b.WriteString(" });\n    if (!resp.ok) throw new Error(`HTTP ${resp.status}`);\n    return resp.json();\n  }\n")
	}
	b.WriteString("}\n")
	return b.String()
}

// GerarPy corta a cópia em Python: classe com urllib (só stdlib).
func GerarPy(s Spec) string {
	var b strings.Builder
	b.WriteString(cabecalho(s, "#"))
	b.WriteString("import json\nimport urllib.parse\nimport urllib.request\n\n\n")
	fmt.Fprintf(&b, "class Cliente:\n    \"\"\"Cliente stub da API %s.\"\"\"\n\n    def __init__(self, base_url=%q):\n        self.base_url = base_url\n", s.Nome, ouPadrao(s.BaseURL, "http://127.0.0.1"))
	for _, op := range s.Operacoes {
		b.WriteString("\n")
		// obrigatórios primeiro, opcionais com =None (regra do Python)
		var args []string
		for _, p := range op.Parametros {
			if p.Obrigatorio {
				args = append(args, Snake(p.Nome)+": "+tipoPy(p.Tipo))
			}
		}
		for _, p := range op.Parametros {
			if !p.Obrigatorio {
				args = append(args, Snake(p.Nome)+": "+tipoPy(p.Tipo)+" | None = None")
			}
		}
		assinatura := "self"
		if len(args) > 0 {
			assinatura += ", " + strings.Join(args, ", ")
		}
		fmt.Fprintf(&b, "    def %s(%s):\n", Snake(op.Nome), assinatura)
		if op.Descricao != "" {
			fmt.Fprintf(&b, "        \"\"\"%s %s — %s\"\"\"\n", strings.ToUpper(op.Metodo), op.Caminho, op.Descricao)
		}
		caminho := op.Caminho
		for _, nome := range parametrosDoCaminho(op) {
			caminho = strings.ReplaceAll(caminho, "{"+nome+"}", "{"+Snake(nome)+"}")
		}
		if len(parametrosDoCaminho(op)) > 0 {
			fmt.Fprintf(&b, "        caminho = f%q\n", caminho)
		} else {
			fmt.Fprintf(&b, "        caminho = %q\n", caminho)
		}
		if qs := paramsPorLocal(op, "query"); len(qs) > 0 {
			b.WriteString("        q = {}\n")
			for _, p := range qs {
				fmt.Fprintf(&b, "        if %s is not None:\n            q[%q] = %s\n", Snake(p.Nome), p.Nome, Snake(p.Nome))
			}
			b.WriteString("        if q:\n            caminho += \"?\" + urllib.parse.urlencode(q)\n")
		}
		if bs := paramsPorLocal(op, "body"); len(bs) > 0 {
			var campos []string
			for _, p := range bs {
				campos = append(campos, fmt.Sprintf("%q: %s", p.Nome, Snake(p.Nome)))
			}
			fmt.Fprintf(&b, "        dados = json.dumps({%s}).encode()\n", strings.Join(campos, ", "))
			fmt.Fprintf(&b, "        req = urllib.request.Request(self.base_url + caminho, data=dados, method=%q, headers={\"Content-Type\": \"application/json\"})\n", strings.ToUpper(op.Metodo))
		} else {
			fmt.Fprintf(&b, "        req = urllib.request.Request(self.base_url + caminho, method=%q)\n", strings.ToUpper(op.Metodo))
		}
		b.WriteString("        with urllib.request.urlopen(req) as resp:\n            return json.loads(resp.read() or b\"null\")\n")
	}
	return b.String()
}

// Gerar devolve a cópia pedida: "go", "ts" ou "py".
func Gerar(s Spec, linguagem string) (string, error) {
	switch linguagem {
	case "go":
		return GerarGo(s), nil
	case "ts":
		return GerarTS(s), nil
	case "py":
		return GerarPy(s), nil
	default:
		return "", fmt.Errorf("linguagem %q desconhecida (use go, ts, py ou todos)", linguagem)
	}
}

// ---- diff entre duas specs ----

type Mudanca struct {
	Operacao string   `json:"operacao"`
	Tipo     string   `json:"tipo"` // adicionada | removida | alterada
	Detalhes []string `json:"detalhes"`
	Breaking bool     `json:"breaking"`
}

type Diff struct {
	De             string    `json:"de"`
	Para           string    `json:"para"`
	Adicionadas    int       `json:"adicionadas"`
	Removidas      int       `json:"removidas"`
	Alteradas      int       `json:"alteradas"`
	Breaking       int       `json:"breaking"`
	SugestaoSemver string    `json:"sugestaoSemver"`
	Mudancas       []Mudanca `json:"mudancas"`
}

// CompararSpecs mostra o que muda de um molde para o outro e o que quebra
// quem já usa as cópias antigas.
func CompararSpecs(antes, depois Spec) Diff {
	d := Diff{De: antes.Nome + " " + antes.Versao, Para: depois.Nome + " " + depois.Versao, Mudancas: []Mudanca{}}
	mapAntes := map[string]Operacao{}
	for _, op := range antes.Operacoes {
		mapAntes[op.Nome] = op
	}
	mapDepois := map[string]Operacao{}
	for _, op := range depois.Operacoes {
		mapDepois[op.Nome] = op
	}
	var nomes []string
	for nome := range mapAntes {
		nomes = append(nomes, nome)
	}
	for nome := range mapDepois {
		if _, ok := mapAntes[nome]; !ok {
			nomes = append(nomes, nome)
		}
	}
	sort.Strings(nomes)
	for _, nome := range nomes {
		a, temA := mapAntes[nome]
		b, temB := mapDepois[nome]
		switch {
		case !temA:
			d.Adicionadas++
			d.Mudancas = append(d.Mudancas, Mudanca{nome, "adicionada",
				[]string{fmt.Sprintf("nova operação %s %s", strings.ToUpper(b.Metodo), b.Caminho)}, false})
		case !temB:
			d.Removidas++
			d.Breaking++
			d.Mudancas = append(d.Mudancas, Mudanca{nome, "removida",
				[]string{fmt.Sprintf("operação %s %s some; quem chama quebra", strings.ToUpper(a.Metodo), a.Caminho)}, true})
		default:
			var detalhes []string
			breaking := false
			if !strings.EqualFold(a.Metodo, b.Metodo) {
				detalhes = append(detalhes, fmt.Sprintf("método %s → %s", strings.ToUpper(a.Metodo), strings.ToUpper(b.Metodo)))
				breaking = true
			}
			if a.Caminho != b.Caminho {
				detalhes = append(detalhes, fmt.Sprintf("caminho %s → %s", a.Caminho, b.Caminho))
				breaking = true
			}
			if a.Resposta != b.Resposta && a.Resposta != "" && b.Resposta != "" {
				detalhes = append(detalhes, fmt.Sprintf("resposta %s → %s", a.Resposta, b.Resposta))
				breaking = true
			}
			pa := map[string]Parametro{}
			for _, p := range a.Parametros {
				pa[p.Nome] = p
			}
			pb := map[string]Parametro{}
			for _, p := range b.Parametros {
				pb[p.Nome] = p
			}
			var pnomes []string
			for n := range pa {
				pnomes = append(pnomes, n)
			}
			for n := range pb {
				if _, ok := pa[n]; !ok {
					pnomes = append(pnomes, n)
				}
			}
			sort.Strings(pnomes)
			for _, n := range pnomes {
				antesP, temAntes := pa[n]
				depoisP, temDepois := pb[n]
				switch {
				case !temAntes:
					if depoisP.Obrigatorio {
						detalhes = append(detalhes, fmt.Sprintf("parâmetro obrigatório novo: %s (%s, %s)", n, depoisP.Tipo, depoisP.Local))
						breaking = true
					} else {
						detalhes = append(detalhes, fmt.Sprintf("parâmetro opcional novo: %s (%s, %s)", n, depoisP.Tipo, depoisP.Local))
					}
				case !temDepois:
					detalhes = append(detalhes, fmt.Sprintf("parâmetro removido: %s", n))
					breaking = true
				default:
					if antesP.Tipo != depoisP.Tipo {
						detalhes = append(detalhes, fmt.Sprintf("parâmetro %s: tipo %s → %s", n, antesP.Tipo, depoisP.Tipo))
						breaking = true
					}
					if antesP.Local != depoisP.Local {
						detalhes = append(detalhes, fmt.Sprintf("parâmetro %s: local %s → %s", n, antesP.Local, depoisP.Local))
						breaking = true
					}
					if !antesP.Obrigatorio && depoisP.Obrigatorio {
						detalhes = append(detalhes, fmt.Sprintf("parâmetro %s virou obrigatório", n))
						breaking = true
					}
					if antesP.Obrigatorio && !depoisP.Obrigatorio {
						detalhes = append(detalhes, fmt.Sprintf("parâmetro %s virou opcional", n))
					}
				}
			}
			if len(detalhes) > 0 {
				d.Alteradas++
				if breaking {
					d.Breaking++
				}
				d.Mudancas = append(d.Mudancas, Mudanca{nome, "alterada", detalhes, breaking})
			}
		}
	}
	switch {
	case d.Breaking > 0:
		d.SugestaoSemver = "major (há quebra de compatibilidade)"
	case d.Adicionadas > 0:
		d.SugestaoSemver = "minor (só novidades compatíveis)"
	default:
		d.SugestaoSemver = "patch (sem mudança de superfície)"
	}
	return d
}

func (d Diff) ResumoTexto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Diff %s → %s\n", d.De, d.Para)
	fmt.Fprintf(&b, "  adicionadas: %d · removidas: %d · alteradas: %d · breaking: %d\n",
		d.Adicionadas, d.Removidas, d.Alteradas, d.Breaking)
	for _, m := range d.Mudancas {
		sinal := map[string]string{"adicionada": "+", "removida": "−", "alterada": "~"}[m.Tipo]
		quebra := ""
		if m.Breaking {
			quebra = " [BREAKING]"
		}
		fmt.Fprintf(&b, "  %s %s (%s)%s\n", sinal, m.Operacao, m.Tipo, quebra)
		for _, det := range m.Detalhes {
			fmt.Fprintf(&b, "      %s\n", det)
		}
	}
	fmt.Fprintf(&b, "  sugestão semver: %s\n", d.SugestaoSemver)
	return b.String()
}
