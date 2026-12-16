<p align="center"><img src="assets/demo.gif" alt="ARA 792 cortando cópias Go, TypeScript e Python de um molde de API" width="820"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 792: chave-molde de latão com etiqueta" width="140"></p>

# ARA 792 — SDK Generator

**Um molde, três cópias.** Você descreve a sua API num JSON simples — o molde — e a fábrica corta clientes stub prontos para usar em **Go**, **TypeScript** e **Python**. Quando o molde muda, ela mostra o que mudou e o que **quebra** para quem já usa as cópias antigas, com sugestão de versão semver.

Tudo roda na sua máquina: servidor só em `127.0.0.1:7920`, zero dependências (só a biblioteca padrão do Go), nenhuma chamada de rede, nenhuma telemetria.

![Print da fábrica de chaves: quadro de moldes com chaves de latão penduradas e bancada de corte](assets/print.png)

## O que faz

- **Valida o molde** antes de cortar: nome da API, operações com nome de identificador válido e único, método (`GET`/`POST`/`PUT`/`PATCH`/`DELETE`), caminho começando com `/`, parâmetros com tipo (`texto`/`inteiro`/`numero`/`booleano`) e local (`query`/`path`/`header`/`body`) conhecidos — e confere que todo `{id}` do caminho foi declarado (e vice-versa). Erros reprovam; avisos (operação sem descrição, parâmetro de path opcional) só chamam atenção.
- **Corta três cópias determinísticas** (mesma spec → mesmo código, byte a byte):
  - **Go**: `package cliente`, struct `Cliente` com `BaseURL`/`HTTP`, um método exportado por operação, query com `url.Values`, corpo JSON, código já formatado com `gofmt`;
  - **TypeScript**: classe `Cliente` com `fetch`, parâmetros opcionais com `?`, tipos `string`/`number`/`boolean`;
  - **Python**: classe `Cliente` só com `urllib` da stdlib, métodos em `snake_case`, opcionais com `= None`.
- **Compara dois moldes** (`diff`): operações adicionadas, removidas e alteradas, detalhe por parâmetro. É **breaking** remover operação, mudar método/caminho/resposta, remover parâmetro, mudar tipo/local, tornar parâmetro obrigatório ou adicionar parâmetro obrigatório novo. Daí sai a sugestão semver: `major` se quebra, `minor` se só adiciona, `patch` se nada muda.
- **Métricas do molde**: operações por método, parâmetros (e quantos obrigatórios), cobertura de descrições e linhas de cada cópia gerada.

## Demo (saída real)

```console
$ ./bin/ara792 demo
ARA 792 — SDK Generator · fábrica de chaves (demo, dados fictícios)
Molde: Livraria 1.0.0 · https://api.livraria.exemplo/v1
Validação: molde aprovado, 0 erro(s), 0 aviso(s)
Operações: 5 (DELETE 1, GET 2, PATCH 1, POST 1) · parâmetros: 9 (6 obrigatórios) · descrições: 100%
Cópias cortadas do molde: Go 115 linhas · TypeScript 50 linhas · Python 56 linhas
  🔑 listarLivros       GET /livros → Go ListarLivros() · TS listarLivros() · Py listar_livros()
  🔑 obterLivro         GET /livros/{id} → Go ObterLivro() · TS obterLivro() · Py obter_livro()
  🔑 criarLivro         POST /livros → Go CriarLivro() · TS criarLivro() · Py criar_livro()
  🔑 atualizarEstoque   PATCH /livros/{id}/estoque → Go AtualizarEstoque() · TS atualizarEstoque() · Py atualizar_estoque()
  🔑 removerLivro       DELETE /livros/{id} → Go RemoverLivro() · TS removerLivro() · Py remover_livro()

Comparando o molde v1 com o v2 (exemplo/api-v2.json):
Diff Livraria 1.0.0 → Livraria 2.0.0
  adicionadas: 1 · removidas: 1 · alteradas: 2 · breaking: 2
  − atualizarEstoque (removida) [BREAKING]
      operação PATCH /livros/{id}/estoque some; quem chama quebra
  ~ criarLivro (alterada)
      parâmetro opcional novo: isbn (texto, body)
  + emprestarLivro (adicionada)
      nova operação POST /livros/{id}/emprestimo
  ~ listarLivros (alterada) [BREAKING]
      parâmetro obrigatório novo: filial (texto, query)
  sugestão semver: major (há quebra de compatibilidade)

Gere as suas: ara792 gerar exemplo/api.json todos
```

## Como rodar

Pré-requisito: Go 1.22+ (só isso — sem `go get`, sem dependências).

```bash
./bin/ara792 demo                                  # molde de exemplo, cópias e diff v1→v2
./bin/ara792 gerar exemplo/api.json todos          # corta cliente.go + cliente.ts + cliente.py
./bin/ara792 gerar exemplo/api.json go             # só a cópia em Go (ou ts, ou py)
./bin/ara792 diff exemplo/api.json exemplo/api-v2.json   # o que muda e o que quebra
./bin/ara792 grafico assets/grafico.svg            # gráfico das cópias (SVG determinístico)
./bin/ara792 serve                                 # fábrica web em http://127.0.0.1:7920
./bin/ara792 --version
make check                                         # testes + gráfico + demo + gerar + diff
```

O lançador `bin/ara792` compila o binário na primeira vez (e recompila se algum `.go` mudar).

## O molde (formato da spec)

```json
{
  "nome": "Livraria",
  "versao": "1.0.0",
  "baseUrl": "https://api.livraria.exemplo/v1",
  "operacoes": [
    {
      "nome": "obterLivro",
      "metodo": "GET",
      "caminho": "/livros/{id}",
      "descricao": "Busca um livro pelo id.",
      "parametros": [
        {"nome": "id", "tipo": "inteiro", "obrigatorio": true, "local": "path"}
      ],
      "resposta": "Livro"
    }
  ]
}
```

Exemplos completos em [`exemplo/api.json`](exemplo/api.json) (v1, 5 operações) e [`exemplo/api-v2.json`](exemplo/api-v2.json) (v2, com quebra proposital para o diff mostrar).

## Interface web — a fábrica de chaves

`./bin/ara792 serve` abre em **http://127.0.0.1:7920** uma fábrica de chaves: à esquerda, o **quadro perfurado** com cada operação pendurada como chave-molde de latão com etiqueta de papel; à direita, a **bancada de corte**, onde você edita o molde, corta as três cópias (abas `cliente.go`/`cliente.ts`/`cliente.py`) ou compara com o molde v2.

## API JSON (local)

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok": true, "agente": "ara792", "versao": "1.0.0", "porta": 7920}` |
| `GET /api/demo` | spec de exemplo, validação, métricas e diff v1→v2 |
| `POST /api/gerar` | corpo `{"spec": {...}, "linguagem": "go\|ts\|py\|todos"}` → validação, métricas e código(s) |
| `POST /api/diff` | corpo `{"antes": {...}, "depois": {...}}` → mudanças, breaking e sugestão semver |

## Gráfico

![Gráfico: três chaves de latão com comprimento proporcional às linhas de cada cópia](assets/grafico.svg)

Gerado pelo próprio código (`./bin/ara792 grafico`), determinístico byte a byte — o `make check` e o CI fazem `diff` contra o arquivo versionado.

## Testes

```bash
make test   # go vet + go test ./... -count=1
```

19 testes cobrindo validação (erros e avisos), geração nas três linguagens (incl. imports sob medida no Go), métricas, diff (breaking, minor, patch), demo e gráfico determinísticos, exemplos do disco batendo com a spec embutida e o servidor via `httptest` (health, demo, gerar, diff e página).

## Privacidade e limites honestos

- **Local e privado**: nada sai da máquina; o servidor escuta só em `127.0.0.1`. A `baseUrl` da spec entra como texto no código gerado — quem chama a API é o cliente gerado, quando você o usar.
- Os stubs são **ponto de partida**, não SDK completo: sem autenticação, retries, paginação automática nem tipos de resposta gerados (o Go devolve `[]byte`, o TS `Promise<unknown>`, o Python o JSON decodificado). Revise antes de usar em produção.
- A spec é um formato próprio e enxuto (não é OpenAPI): ótimo para APIs pequenas e protótipos; para contratos grandes, um gerador OpenAPI completo faz mais sentido.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
