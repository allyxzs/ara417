package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Schema é o subconjunto documentado de JSON Schema que o Molde entende:
// type, required, properties, items, enum, format (básico) e
// additionalProperties (booleano ou schema). title/description são aceitos
// e ignorados. Qualquer outra palavra-chave é recusada com erro claro,
// em vez de ser silenciosamente ignorada.
type Schema struct {
	Type       string
	Required   []string
	Properties map[string]*Schema
	Items      *Schema
	Enum       []any
	HasEnum    bool
	Format     string
	// Additional: nil = permitido; AdditionalBool=false = proibido;
	// AdditionalSchema != nil = extras validados contra esse schema.
	AdditionalBool   *bool
	AdditionalSchema *Schema
}

var allowedKeywords = map[string]bool{
	"type": true, "required": true, "properties": true, "items": true,
	"enum": true, "format": true, "additionalProperties": true,
	"title": true, "description": true,
}

var allowedTypes = map[string]bool{
	"string": true, "number": true, "integer": true, "boolean": true,
	"object": true, "array": true, "null": true,
}

var allowedFormats = map[string]bool{
	"email": true, "date": true, "date-time": true, "uuid": true, "uri": true,
}

// ParseSchema lê e confere um schema do subconjunto suportado.
func ParseSchema(data []byte) (*Schema, error) {
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("schema não é JSON válido: %w", err)
	}
	return parseSchemaValue(raw, "$")
}

func parseSchemaValue(raw any, where string) (*Schema, error) {
	obj, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("schema em %s precisa ser um objeto JSON", where)
	}
	keys := sortedKeys(obj)
	for _, k := range keys {
		if !allowedKeywords[k] {
			return nil, fmt.Errorf("palavra-chave não suportada em %s: %q (subconjunto: type, required, properties, items, enum, format, additionalProperties)", where, k)
		}
	}
	s := &Schema{Properties: map[string]*Schema{}}
	if v, ok := obj["type"]; ok {
		t, ok := v.(string)
		if !ok || !allowedTypes[t] {
			return nil, fmt.Errorf("type inválido em %s: %v", where, v)
		}
		s.Type = t
	}
	if v, ok := obj["format"]; ok {
		f, ok := v.(string)
		if !ok || !allowedFormats[f] {
			return nil, fmt.Errorf("format não suportado em %s: %v (use email, date, date-time, uuid ou uri)", where, v)
		}
		s.Format = f
	}
	if v, ok := obj["required"]; ok {
		arr, ok := v.([]any)
		if !ok {
			return nil, fmt.Errorf("required em %s precisa ser uma lista de nomes", where)
		}
		for _, item := range arr {
			name, ok := item.(string)
			if !ok || name == "" {
				return nil, fmt.Errorf("required em %s contém item que não é nome de campo", where)
			}
			s.Required = append(s.Required, name)
		}
		sort.Strings(s.Required)
	}
	if v, ok := obj["properties"]; ok {
		props, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("properties em %s precisa ser um objeto", where)
		}
		for _, name := range sortedKeys(props) {
			sub, err := parseSchemaValue(props[name], where+"."+name)
			if err != nil {
				return nil, err
			}
			s.Properties[name] = sub
		}
	}
	if v, ok := obj["items"]; ok {
		sub, err := parseSchemaValue(v, where+"[]")
		if err != nil {
			return nil, err
		}
		s.Items = sub
	}
	if v, ok := obj["enum"]; ok {
		arr, ok := v.([]any)
		if !ok || len(arr) == 0 {
			return nil, fmt.Errorf("enum em %s precisa ser uma lista não vazia", where)
		}
		s.Enum = arr
		s.HasEnum = true
	}
	if v, ok := obj["additionalProperties"]; ok {
		switch ap := v.(type) {
		case bool:
			s.AdditionalBool = &ap
		case map[string]any:
			sub, err := parseSchemaValue(ap, where+".*")
			if err != nil {
				return nil, err
			}
			s.AdditionalSchema = sub
		default:
			return nil, fmt.Errorf("additionalProperties em %s precisa ser true, false ou um schema", where)
		}
	}
	return s, nil
}

// Violation é uma não-conformidade apontada com caminho JSON.
type Violation struct {
	Path     string `json:"caminho"`
	Rule     string `json:"regra"`
	Expected string `json:"esperado"`
	Got      string `json:"encontrado"`
	Message  string `json:"mensagem"`
}

func typeOf(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		if x == math.Trunc(x) && !math.IsInf(x, 0) {
			return "integer"
		}
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	default:
		return fmt.Sprintf("%T", v)
	}
}

func typeMatches(want string, v any) bool {
	got := typeOf(v)
	if want == "number" && got == "integer" {
		return true
	}
	return want == got
}

func shortValue(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	s := string(b)
	if len(s) > 60 {
		s = s[:57] + "..."
	}
	return s
}

var (
	emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	uuidRe  = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

func formatOK(format, s string) bool {
	switch format {
	case "email":
		return emailRe.MatchString(s)
	case "uuid":
		return uuidRe.MatchString(s)
	case "date":
		_, err := time.Parse("2006-01-02", s)
		return err == nil
	case "date-time":
		_, err := time.Parse(time.RFC3339, s)
		return err == nil
	case "uri":
		u, err := url.Parse(s)
		return err == nil && u.Scheme != "" && u.Host != ""
	}
	return true
}

// Validate confere um payload contra o schema e devolve as violações
// ordenadas por caminho e regra (determinístico).
func Validate(s *Schema, payload any) []Violation {
	var out []Violation
	validateInto(s, payload, "$", &out)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Rule < out[j].Rule
	})
	if out == nil {
		out = []Violation{}
	}
	return out
}

func validateInto(s *Schema, v any, path string, out *[]Violation) {
	add := func(rule, expected, got, msg string) {
		*out = append(*out, Violation{Path: path, Rule: rule, Expected: expected, Got: got, Message: msg})
	}
	if s.Type != "" && !typeMatches(s.Type, v) {
		add("type", s.Type, typeOf(v), fmt.Sprintf("tipo errado: o molde pede %s, a peça trouxe %s", s.Type, typeOf(v)))
		return // sem o tipo certo, as demais conferências não fazem sentido
	}
	if s.HasEnum {
		found := false
		for _, e := range s.Enum {
			if canonical(e) == canonical(v) {
				found = true
				break
			}
		}
		if !found {
			vals := make([]string, len(s.Enum))
			for i, e := range s.Enum {
				vals[i] = shortValue(e)
			}
			add("enum", strings.Join(vals, " | "), shortValue(v), "valor fora da lista permitida pelo molde")
		}
	}
	if s.Format != "" {
		if str, ok := v.(string); ok && !formatOK(s.Format, str) {
			add("format", s.Format, shortValue(v), fmt.Sprintf("formato %s não confere", s.Format))
		}
	}
	if obj, ok := v.(map[string]any); ok {
		for _, req := range s.Required {
			if _, present := obj[req]; !present {
				*out = append(*out, Violation{
					Path: path + "." + req, Rule: "required",
					Expected: "campo presente", Got: "ausente",
					Message: "campo obrigatório faltando na peça",
				})
			}
		}
		for _, name := range sortedKeys(obj) {
			child := path + "." + name
			if sub, known := s.Properties[name]; known {
				validateInto(sub, obj[name], child, out)
			} else if s.AdditionalSchema != nil {
				validateInto(s.AdditionalSchema, obj[name], child, out)
			} else if s.AdditionalBool != nil && !*s.AdditionalBool {
				*out = append(*out, Violation{
					Path: child, Rule: "additionalProperties",
					Expected: "nenhum campo extra", Got: typeOf(obj[name]),
					Message: "campo que não existe no molde (additionalProperties: false)",
				})
			}
		}
	}
	if arr, ok := v.([]any); ok && s.Items != nil {
		for i, item := range arr {
			validateInto(s.Items, item, fmt.Sprintf("%s[%d]", path, i), out)
		}
	}
}

func canonical(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
