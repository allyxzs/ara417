# ARA 417 — Molde

<img src="assets/logo.svg" alt="Logo do ARA 417 Molde: um flange recém-fundido saindo do molde" width="140">

**A peça só sai se couber no molde.**

![Demonstração do ARA 417 Molde: a peça sai do molde e a ficha de inspeção recebe os carimbos](assets/demo.gif)

Validador **100% local** de schemas e payloads JSON. Você entrega o molde
(um schema, num subconjunto documentado de JSON Schema) e as peças
(payloads de exemplo); o Molde inspeciona cada uma na bancada, aponta cada
violação com o caminho exato (`$.cliente.email`, `$.itens[0].qtd`), detecta
o **drift** entre os payloads reais e o schema — campos novos que ninguém
declarou, obrigatórios que somem, tipos que mudaram — e mede com o
paquímetro a **cobertura**: quantos campos do molde os seus exemplos
realmente exercitam. Nada sai da sua máquina: sem rede, sem nuvem, sem
conta. Go, só biblioteca padrão.

![A oficina do Molde: bancada de fundição, molde aberto, flange sob o paquímetro e ficha de inspeção carimbada](assets/print.png)

## Como rodar

Pré-requisito: Go 1.22 ou mais novo. Nada é baixado — só biblioteca padrão.

```sh
./bin/ara417 demo                                  # exemplo embutido (determinístico)
./bin/ara417 scan schema.json payloads.json        # valida arquivos locais
./bin/ara417 scan --json schema.json a.json b.json # o mesmo, em JSON
./bin/ara417 serve                                 # oficina web em http://127.0.0.1:4170
./bin/ara417 grafico > assets/grafico.svg          # gráfico do exemplo (SVG)
./bin/ara417 help
make test                                          # go vet + testes
```

Cada arquivo de payload pode conter um objeto JSON ou uma lista deles
(todos entram no mesmo lote). Códigos de saída: `0` = todas as peças
aprovadas, `1` = alguma reprovada, `2` = erro de uso ou de leitura.

A oficina web escuta **somente em 127.0.0.1:4170** (porta configurável:
`./bin/ara417 serve 8080`, sempre só no loopback). Nela você cola o schema
e os payloads na ficha de inspeção e recebe os carimbos APROVADO/REPROVADO
por peça, as violações com caminho, o drift e o paquímetro de cobertura.

## O subconjunto de schema

O Molde entende — e documenta — este subconjunto de JSON Schema:

| Palavra-chave | Significado |
|---|---|
| `type` | `string`, `number`, `integer`, `boolean`, `object`, `array` ou `null` |
| `required` | lista de campos obrigatórios do objeto |
| `properties` | schema de cada campo conhecido |
| `items` | schema de cada item da lista |
| `enum` | lista fechada de valores permitidos |
| `format` | `email`, `date`, `date-time` (RFC 3339), `uuid` ou `uri` |
| `additionalProperties` | `false` proíbe campo extra; um schema valida os extras contra ele; ausente/`true` permite |
| `title`, `description` | aceitos e ignorados |

Qualquer outra palavra-chave (`$ref`, `allOf`, `pattern`, `minimum`…) é
**recusada com erro claro**, nunca ignorada em silêncio — um molde que você
acha que está conferindo e não está é pior do que nenhum molde.

## O que a inspeção entrega

- **Violações com caminho** — regra, esperado e encontrado, por payload,
  em ordem determinística.
- **Drift** — campos novos fora do molde (só o topo: `$.extra.sub` conta
  como `$.extra`), obrigatórios ausentes (em quantos payloads), tipos
  observados que fugiram do tipo declarado e campos do molde que nenhum
  payload exercitou.
- **Cobertura** — campos do molde exercitados ÷ campos do molde, com
  caminhos normalizados para listas (`$.itens[].qtd`).

## Exemplo embutido e valores-âncora

`./bin/ara417 demo` inspeciona o molde de um pedido de loja contra quatro
payloads. Os números são fixos e conferidos pelos testes:

- 4 peças · **2 aprovadas · 2 reprovadas · 7 violações** (0, 5, 2, 0 por peça)
- peça 2: `$.cliente.email` (format), `$.desconto` (additionalProperties),
  `$.id` (format uuid), `$.itens[0].qtd` (type: integer × string),
  `$.status` (enum)
- peça 3: `$.cliente.email` e `$.total` (required)
- drift: campo novo `$.desconto`; tipo mudado em `$.itens[].qtd`
  (integer no molde; observado integer e string); `$.observacao` nunca
  exercitado
- cobertura: **11 de 12 campos (91,7%)**

![Gráfico do exemplo: violações por peça e paquímetro de cobertura](assets/grafico.svg)

O gráfico acima é gerado pelo próprio código (`./bin/ara417 grafico`) e os
testes conferem `assets/grafico.svg` byte a byte.

## API JSON local

| Rota | Método | O que faz |
|---|---|---|
| `/` | GET | a oficina (HTML, fontes do sistema, sem CDN) |
| `/api/health` | GET | `{"ok":true,"servico":"ara417-molde",...}` |
| `/api/demo` | GET | schema, payloads e relatório do exemplo embutido |
| `/api/validate` | POST | `{"schema": {...}, "payloads": [...]}` (ou `"payload"` singular) → relatório completo |

Respostas: `200` em sucesso, `400` para JSON/schema inválido (com a
mensagem do problema), `404` para caminho desconhecido e `405` para método
errado. O relatório usa chaves em português: `total_payloads`, `validos`,
`invalidos`, `total_violacoes`, `resultados[].violacoes[]`
(`caminho`, `regra`, `esperado`, `encontrado`, `mensagem`), `drift`
(`campos_novos`, `obrigatorios_ausentes`, `tipos_mudados`,
`nunca_exercitados`) e `cobertura` (`campos_no_molde`,
`campos_exercitados`, `percentual`).

## Privacidade

Tudo roda na sua máquina. O servidor escuta só em `127.0.0.1`, o CLI lê
apenas os arquivos que você apontar, e nenhum schema ou payload é enviado
para lugar nenhum. Sem telemetria, sem dependências externas, sem build
de frontend.

## Limitações

- É um **subconjunto** de JSON Schema (tabela acima): sem `$ref`, sem
  composição (`allOf`/`anyOf`/`oneOf`), sem `pattern`, sem limites
  numéricos ou de tamanho. Schema fora do subconjunto é recusado com erro.
- `format` é uma conferência básica (regex/parse), não uma validação
  completa de RFC para e-mail ou URI.
- Números seguem o JSON do Go (`float64`): inteiros muito grandes podem
  perder precisão, como em qualquer parser JSON comum.
- A cobertura conta campos declarados em `properties` (inclusive aninhados
  e dentro de `items`); campos livres de `additionalProperties` não entram
  na conta.

## Estrutura

```
main.go        CLI: demo / scan / serve / grafico / help
schema.go      subconjunto de JSON Schema + validação com caminhos
drift.go       drift e cobertura do lote
examples.go    exemplo embutido determinístico
chart.go       grafico.svg gerado pelo código
server.go      API JSON em 127.0.0.1
page.go        a oficina de fundição (HTML/CSS/JS, sem CDN)
ara417_test.go testes do núcleo, da API e do gráfico byte a byte
bin/ara417     lançador local (go run ou build/ara417)
tools/         gerador dos assets (Pillow)
assets/        logo.svg, demo.gif, print.png, grafico.svg
```

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
