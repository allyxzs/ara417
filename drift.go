package main

import (
	"math"
	"sort"
	"strings"
)

// PayloadResult é o veredito de uma peça (payload) inspecionada.
type PayloadResult struct {
	Index      int         `json:"indice"`
	Valid      bool        `json:"valido"`
	Violations []Violation `json:"violacoes"`
}

// FieldCount conta em quantos payloads um caminho apareceu (ou faltou).
type FieldCount struct {
	Path  string `json:"caminho"`
	Count int    `json:"payloads"`
}

// TypeChange registra um campo cujo tipo observado fugiu do molde.
type TypeChange struct {
	Path       string   `json:"caminho"`
	SchemaType string   `json:"tipo_no_molde"`
	Observed   []string `json:"tipos_observados"`
}

// Drift é o desvio entre os payloads reais e o schema.
type Drift struct {
	NewFields       []FieldCount `json:"campos_novos"`
	MissingRequired []FieldCount `json:"obrigatorios_ausentes"`
	NeverExercised  []string     `json:"nunca_exercitados"`
	TypeChanges     []TypeChange `json:"tipos_mudados"`
}

// Coverage mede quantos campos do molde os payloads exercitaram.
type Coverage struct {
	FieldsTotal     int      `json:"campos_no_molde"`
	FieldsExercised int      `json:"campos_exercitados"`
	Percent         float64  `json:"percentual"`
	Exercised       []string `json:"exercitados"`
	Unexercised     []string `json:"nao_exercitados"`
}

// Report é a ficha de inspeção completa de um lote de payloads.
type Report struct {
	Total           int             `json:"total_payloads"`
	Valid           int             `json:"validos"`
	Invalid         int             `json:"invalidos"`
	TotalViolations int             `json:"total_violacoes"`
	Results         []PayloadResult `json:"resultados"`
	Drift           Drift           `json:"drift"`
	Coverage        Coverage        `json:"cobertura"`
}

// schemaFields lista os caminhos de campo do molde (normalizados, com []
// para itens de lista), em ordem alfabética.
func schemaFields(s *Schema) []string {
	var out []string
	var walk func(s *Schema, path string)
	walk = func(s *Schema, path string) {
		names := make([]string, 0, len(s.Properties))
		for n := range s.Properties {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			child := path + "." + n
			out = append(out, child)
			sub := s.Properties[n]
			walk(sub, child)
			if sub.Items != nil {
				walk(sub.Items, child+"[]")
			}
		}
	}
	walk(s, "$")
	sort.Strings(out)
	return out
}

// schemaFieldTypes mapeia caminho normalizado -> tipo declarado (se houver).
func schemaFieldTypes(s *Schema) map[string]string {
	out := map[string]string{}
	var walk func(s *Schema, path string)
	walk = func(s *Schema, path string) {
		for name, sub := range s.Properties {
			child := path + "." + name
			if sub.Type != "" {
				out[child] = sub.Type
			}
			walk(sub, child)
			if sub.Items != nil {
				if sub.Items.Type != "" && len(sub.Items.Properties) == 0 {
					out[child+"[]"] = sub.Items.Type
				}
				walk(sub.Items, child+"[]")
			}
		}
	}
	walk(s, "$")
	return out
}

// observedPaths coleta, por payload, os caminhos normalizados presentes e
// os tipos observados em cada caminho.
func observedPaths(v any, path string, present map[string]bool, types map[string]map[string]bool) {
	if path != "$" {
		present[path] = true
		if types[path] == nil {
			types[path] = map[string]bool{}
		}
		types[path][typeOf(v)] = true
	}
	switch x := v.(type) {
	case map[string]any:
		for _, name := range sortedKeys(x) {
			observedPaths(x[name], path+"."+name, present, types)
		}
	case []any:
		for _, item := range x {
			observedPaths(item, path+"[]", present, types)
		}
	}
}

// missingRequiredPaths lista os caminhos obrigatórios ausentes num payload.
func missingRequiredPaths(s *Schema, v any, path string, out *[]string) {
	obj, ok := v.(map[string]any)
	if !ok {
		return
	}
	for _, req := range s.Required {
		if _, present := obj[req]; !present {
			*out = append(*out, path+"."+req)
		}
	}
	for name, sub := range s.Properties {
		if val, present := obj[name]; present {
			child := path + "." + name
			missingRequiredPaths(sub, val, child, out)
			if sub.Items != nil {
				if arr, ok := val.([]any); ok {
					for _, item := range arr {
						missingRequiredPaths(sub.Items, item, child+"[]", out)
					}
				}
			}
		}
	}
}

// Analyze valida o lote inteiro e monta drift + cobertura.
func Analyze(s *Schema, payloads []any) Report {
	rep := Report{Total: len(payloads), Results: []PayloadResult{}}
	fields := schemaFields(s)
	fieldSet := map[string]bool{}
	for _, f := range fields {
		fieldSet[f] = true
	}
	fieldTypes := schemaFieldTypes(s)

	exercised := map[string]bool{}
	newFieldCount := map[string]int{}
	missingCount := map[string]int{}
	observedTypes := map[string]map[string]bool{}

	for i, p := range payloads {
		violations := Validate(s, p)
		valid := len(violations) == 0
		if valid {
			rep.Valid++
		} else {
			rep.Invalid++
		}
		rep.TotalViolations += len(violations)
		rep.Results = append(rep.Results, PayloadResult{Index: i, Valid: valid, Violations: violations})

		present := map[string]bool{}
		typesHere := map[string]map[string]bool{}
		observedPaths(p, "$", present, typesHere)
		for path := range present {
			if fieldSet[path] {
				exercised[path] = true
			} else if isTopmostNew(path, fieldSet) {
				newFieldCount[path]++
			}
		}
		for path, ts := range typesHere {
			if observedTypes[path] == nil {
				observedTypes[path] = map[string]bool{}
			}
			for t := range ts {
				observedTypes[path][t] = true
			}
		}
		var missing []string
		missingRequiredPaths(s, p, "$", &missing)
		seen := map[string]bool{}
		for _, m := range missing {
			if !seen[m] {
				seen[m] = true
				missingCount[m]++
			}
		}
	}

	rep.Drift.NewFields = countsSorted(newFieldCount)
	rep.Drift.MissingRequired = countsSorted(missingCount)

	var exercisedList, unexercisedList []string
	for _, f := range fields {
		if exercised[f] {
			exercisedList = append(exercisedList, f)
		} else {
			unexercisedList = append(unexercisedList, f)
		}
	}
	if exercisedList == nil {
		exercisedList = []string{}
	}
	if unexercisedList == nil {
		unexercisedList = []string{}
	}
	rep.Drift.NeverExercised = unexercisedList

	rep.Drift.TypeChanges = []TypeChange{}
	for _, f := range fields {
		want, ok := fieldTypes[f]
		if !ok {
			continue
		}
		var observed []string
		changed := false
		for t := range observedTypes[f] {
			observed = append(observed, t)
			if !(t == want || (want == "number" && t == "integer")) {
				changed = true
			}
		}
		if changed {
			sort.Strings(observed)
			rep.Drift.TypeChanges = append(rep.Drift.TypeChanges, TypeChange{
				Path: f, SchemaType: want, Observed: observed,
			})
		}
	}

	percent := 100.0
	if len(fields) > 0 {
		percent = math.Round(float64(len(exercisedList))/float64(len(fields))*1000) / 10
	}
	rep.Coverage = Coverage{
		FieldsTotal: len(fields), FieldsExercised: len(exercisedList),
		Percent: percent, Exercised: exercisedList, Unexercised: unexercisedList,
	}
	return rep
}

// isTopmostNew diz se o caminho é um campo novo "de primeiro nível": ele não
// está no molde, mas o pai está (ou é a raiz). Assim $.extra.sub conta uma
// vez só, como $.extra.
func isTopmostNew(path string, fieldSet map[string]bool) bool {
	if strings.HasSuffix(path, "[]") {
		return false // item de lista conhecida não é campo novo
	}
	parent := path
	if idx := strings.LastIndex(path, "."); idx >= 0 {
		parent = path[:idx]
	}
	if parent == "$" || fieldSet[parent] {
		return true
	}
	// pai é item de lista do molde: $.itens[].peso -> pai $.itens[]
	if strings.HasSuffix(parent, "[]") && fieldSet[strings.TrimSuffix(parent, "[]")] {
		return true
	}
	return false
}

func countsSorted(m map[string]int) []FieldCount {
	out := []FieldCount{}
	for path, n := range m {
		out = append(out, FieldCount{Path: path, Count: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}
