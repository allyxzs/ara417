# Changelog — ARA 417 Molde

## 1.0.0 — 2026-12-14

- Primeira versão da oficina: validador local de schemas/payloads JSON em
  Go (só biblioteca padrão), porta 4170 apenas em 127.0.0.1.
- Subconjunto documentado de JSON Schema: `type`, `required`,
  `properties`, `items`, `enum`, `format` básico (email, date, date-time,
  uuid, uri) e `additionalProperties`; palavra-chave fora do subconjunto é
  recusada com erro claro.
- Violações com caminho JSON, drift (campos novos, obrigatórios ausentes,
  tipos mudados, nunca exercitados) e cobertura de campos do molde.
- CLI `bin/ara417` (demo/scan/serve/grafico/help), API JSON
  (`/api/health`, `/api/demo`, `/api/validate` com 200/400/404/405),
  exemplo embutido determinístico (4 peças, 2 aprovadas, 7 violações,
  cobertura 11/12 = 91,7%).
- Interface de oficina de fundição: bancada, molde aberto, peça saindo sob
  o paquímetro, ficha de inspeção com carimbos APROVADO/REPROVADO e
  faíscas discretas; fontes do sistema, sem CDN.
- Testes do núcleo, da API e do `grafico.svg` byte a byte; CI em
  ubuntu-24.04 com setup-go.
