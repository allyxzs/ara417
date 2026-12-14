package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const version = "1.0.0"

const usage = `ARA 417 — Molde · A peça só sai se couber no molde.
Validador local de schemas e payloads JSON: violações com caminho,
drift entre payloads e schema e cobertura de campos. Go, só biblioteca
padrão, 100% local — nada sai da sua máquina.

Uso:
  bin/ara417 demo                          exemplo embutido (determinístico)
  bin/ara417 scan <schema> <payloads...>   valida arquivos JSON locais
  bin/ara417 scan --json <schema> <...>    o mesmo, em JSON
  bin/ara417 serve [porta]                 web em 127.0.0.1:4170 (padrão)
  bin/ara417 grafico                       SVG do exemplo (stdout)
  bin/ara417 help                          esta ajuda
  bin/ara417 --version                     versão

Cada arquivo de payload pode conter um objeto JSON ou uma lista deles.
Códigos de saída: 0 = todas as peças aprovadas · 1 = alguma reprovada ·
2 = erro de uso ou de leitura. Schema: subconjunto documentado no README
(type, required, properties, items, enum, format, additionalProperties).
`

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	if len(args) == 0 {
		fmt.Print(usage)
		return 2
	}
	switch args[0] {
	case "demo":
		printReport(DemoReport(), "exemplo embutido — molde do pedido, 4 peças")
		return 0
	case "scan":
		return cmdScan(args[1:])
	case "serve":
		port := 4170
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "porta inválida:", args[1])
				return 2
			}
			port = p
		}
		if err := Serve(port); err != nil {
			fmt.Fprintln(os.Stderr, "erro ao servir:", err)
			return 2
		}
		return 0
	case "grafico":
		fmt.Print(ChartSVG())
		return 0
	case "help", "--help", "-h":
		fmt.Print(usage)
		return 0
	case "--version", "version":
		fmt.Println("ara417", version)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], usage)
		return 2
	}
}

func cmdScan(args []string) int {
	asJSON := false
	var files []string
	for _, a := range args {
		if a == "--json" {
			asJSON = true
		} else {
			files = append(files, a)
		}
	}
	if len(files) < 2 {
		fmt.Fprintln(os.Stderr, "uso: bin/ara417 scan [--json] <schema.json> <payload.json> [mais payloads...]")
		return 2
	}
	schemaData, err := os.ReadFile(files[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, "não consegui ler o schema:", err)
		return 2
	}
	schema, err := ParseSchema(schemaData)
	if err != nil {
		fmt.Fprintln(os.Stderr, "schema recusado:", err)
		return 2
	}
	var payloads []any
	for _, f := range files[1:] {
		data, err := os.ReadFile(f)
		if err != nil {
			fmt.Fprintln(os.Stderr, "não consegui ler o payload:", err)
			return 2
		}
		var v any
		if err := json.Unmarshal(data, &v); err != nil {
			fmt.Fprintf(os.Stderr, "payload %s não é JSON válido: %v\n", f, err)
			return 2
		}
		if arr, ok := v.([]any); ok {
			payloads = append(payloads, arr...)
		} else {
			payloads = append(payloads, v)
		}
	}
	rep := Analyze(schema, payloads)
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rep)
	} else {
		printReport(rep, fmt.Sprintf("molde %s · %d peça(s)", files[0], rep.Total))
	}
	if rep.Invalid > 0 {
		return 1
	}
	return 0
}

func printReport(rep Report, title string) {
	fmt.Printf("ARA 417 — Molde · %s\n", title)
	fmt.Printf("peças: %d · aprovadas: %d · reprovadas: %d · violações: %d\n\n",
		rep.Total, rep.Valid, rep.Invalid, rep.TotalViolations)
	for _, r := range rep.Results {
		stamp := "APROVADO"
		if !r.Valid {
			stamp = "REPROVADO"
		}
		fmt.Printf("peça %d [%s]\n", r.Index+1, stamp)
		for _, v := range r.Violations {
			fmt.Printf("  %s — %s (esperado: %s; encontrado: %s)\n", v.Path, v.Message, v.Expected, v.Got)
		}
	}
	fmt.Println("\ndrift (payloads × molde):")
	if len(rep.Drift.NewFields) == 0 && len(rep.Drift.MissingRequired) == 0 &&
		len(rep.Drift.TypeChanges) == 0 && len(rep.Drift.NeverExercised) == 0 {
		fmt.Println("  nenhum desvio")
	}
	for _, f := range rep.Drift.NewFields {
		fmt.Printf("  campo novo fora do molde: %s (em %d payload(s))\n", f.Path, f.Count)
	}
	for _, f := range rep.Drift.MissingRequired {
		fmt.Printf("  obrigatório ausente: %s (em %d payload(s))\n", f.Path, f.Count)
	}
	for _, t := range rep.Drift.TypeChanges {
		fmt.Printf("  tipo mudado: %s é %s no molde, observado: %s\n",
			t.Path, t.SchemaType, strings.Join(t.Observed, ", "))
	}
	for _, f := range rep.Drift.NeverExercised {
		fmt.Printf("  nunca exercitado: %s\n", f)
	}
	fmt.Printf("\ncobertura: %d de %d campos do molde exercitados (%s%%)\n",
		rep.Coverage.FieldsExercised, rep.Coverage.FieldsTotal, pctBR(rep.Coverage.Percent))
}

func pctBR(v float64) string {
	return strings.Replace(fmt.Sprintf("%.1f", v), ".", ",", 1)
}
